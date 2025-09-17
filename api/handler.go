package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"blog-system/internal/cache"
	"blog-system/internal/database"
	"blog-system/internal/model"
	"blog-system/internal/search"

	"github.com/gorilla/mux"
)

// Handler contains all the dependencies for handling HTTP requests
type Handler struct {
	db     *database.PostgresDB
	cache  *cache.RedisCache
	search *search.ElasticsearchClient
}

// NewHandler creates a new handler with all dependencies
func NewHandler(db *database.PostgresDB, cache *cache.RedisCache, search *search.ElasticsearchClient) *Handler {
	return &Handler{
		db:     db,
		cache:  cache,
		search: search,
	}
}

// CreatePost handles POST /posts
func (h *Handler) CreatePost(w http.ResponseWriter, r *http.Request) {
	var req model.CreatePostRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if err := req.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Create post in database (with transaction for activity log)
	post, err := h.db.CreatePost(&req)
	if err != nil {
		log.Printf("Failed to create post: %v", err)
		http.Error(w, "Failed to create post", http.StatusInternalServerError)
		return
	}

	// Index post in Elasticsearch
	if err := h.search.IndexPost(post); err != nil {
		log.Printf("Failed to index post in Elasticsearch: %v", err)
		// Don't fail the request, just log the error
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(post)
}

// GetPost handles GET /posts/:id with Cache-Aside pattern
func (h *Handler) GetPost(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	// Check if we should include related posts
	includeRelated := r.URL.Query().Get("include_related") == "true"

	// Try to get from cache first (Cache-Aside pattern)
	post, err := h.cache.GetPost(id)
	if err != nil {
		log.Printf("Cache error: %v", err)
	}

	if post == nil {
		// Cache miss - get from database
		post, err = h.db.GetPostByID(id)
		if err != nil {
			if err.Error() == "post not found" {
				http.Error(w, "Post not found", http.StatusNotFound)
				return
			}
			log.Printf("Failed to get post from database: %v", err)
			http.Error(w, "Failed to get post", http.StatusInternalServerError)
			return
		}

		// Store in cache with 5-minute TTL
		if err := h.cache.SetPost(post); err != nil {
			log.Printf("Failed to cache post: %v", err)
			// Don't fail the request, just log the error
		}
	}

	// If related posts are requested, get them
	var response interface{}
	if includeRelated {
		relatedPosts, err := h.search.FindRelatedPosts(post.ID, []string(post.Tags), 5)
		if err != nil {
			log.Printf("Failed to get related posts: %v", err)
			relatedPosts = []*model.Post{} // Return empty slice on error
		}

		response = &model.PostResponse{
			Post:         post,
			RelatedPosts: relatedPosts,
		}
	} else {
		response = post
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// UpdatePost handles PUT /posts/:id with cache invalidation
func (h *Handler) UpdatePost(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	var req model.UpdatePostRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if err := req.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Update post in database
	post, err := h.db.UpdatePost(id, &req)
	if err != nil {
		if err.Error() == "post not found" {
			http.Error(w, "Post not found", http.StatusNotFound)
			return
		}
		log.Printf("Failed to update post: %v", err)
		http.Error(w, "Failed to update post", http.StatusInternalServerError)
		return
	}

	// Invalidate cache
	if err := h.cache.DeletePost(id); err != nil {
		log.Printf("Failed to invalidate cache: %v", err)
		// Don't fail the request, just log the error
	}

	// Update post in Elasticsearch
	if err := h.search.IndexPost(post); err != nil {
		log.Printf("Failed to update post in Elasticsearch: %v", err)
		// Don't fail the request, just log the error
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(post)
}

// SearchPostsByTag handles GET /posts/search-by-tag?tag=<tag_name>
func (h *Handler) SearchPostsByTag(w http.ResponseWriter, r *http.Request) {
	tag := r.URL.Query().Get("tag")
	if tag == "" {
		http.Error(w, "Tag parameter is required", http.StatusBadRequest)
		return
	}

	posts, err := h.db.SearchPostsByTag(tag)
	if err != nil {
		log.Printf("Failed to search posts by tag: %v", err)
		http.Error(w, "Failed to search posts", http.StatusInternalServerError)
		return
	}

	response := &model.SearchResponse{
		Posts: make([]model.Post, len(posts)),
		Total: len(posts),
	}

	for i, post := range posts {
		response.Posts[i] = *post
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// SearchPosts handles GET /posts/search?q=<query_string>
func (h *Handler) SearchPosts(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		http.Error(w, "Query parameter 'q' is required", http.StatusBadRequest)
		return
	}

	posts, err := h.search.SearchPosts(query)
	if err != nil {
		log.Printf("Failed to search posts: %v", err)
		http.Error(w, "Failed to search posts", http.StatusInternalServerError)
		return
	}

	response := &model.SearchResponse{
		Posts: make([]model.Post, len(posts)),
		Total: len(posts),
	}

	for i, post := range posts {
		response.Posts[i] = *post
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// HealthCheck handles GET /health
func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	health := map[string]string{
		"status": "healthy",
		"service": "blog-api",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(health)
}

// NotFound handles 404 errors
func (h *Handler) NotFound(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]string{
		"error": "Endpoint not found",
		"path":  r.URL.Path,
	})
}

// MethodNotAllowed handles 405 errors
func (h *Handler) MethodNotAllowed(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusMethodNotAllowed)
	json.NewEncoder(w).Encode(map[string]string{
		"error": fmt.Sprintf("Method %s not allowed for this endpoint", r.Method),
		"path":  r.URL.Path,
	})
}

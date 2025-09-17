package search

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"

	"blog-system/config"
	"blog-system/internal/model"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"
)

// ElasticsearchClient wraps the Elasticsearch client
type ElasticsearchClient struct {
	client *elasticsearch.Client
	ctx    context.Context
}

// NewElasticsearchClient creates a new Elasticsearch client
func NewElasticsearchClient(cfg *config.ElasticsearchConfig) (*ElasticsearchClient, error) {
	client, err := elasticsearch.NewClient(elasticsearch.Config{
		Addresses: []string{cfg.URL},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Elasticsearch client: %w", err)
	}

	ctx := context.Background()

	// Test the connection
	res, err := client.Info()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Elasticsearch: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("Elasticsearch connection error: %s", res.String())
	}

	log.Println("Successfully connected to Elasticsearch")

	esClient := &ElasticsearchClient{
		client: client,
		ctx:    ctx,
	}

	// Create the posts index if it doesn't exist
	if err := esClient.createPostsIndex(); err != nil {
		return nil, fmt.Errorf("failed to create posts index: %w", err)
	}

	return esClient, nil
}

// createPostsIndex creates the posts index with proper mapping
func (es *ElasticsearchClient) createPostsIndex() error {
	indexName := "posts"

	// Check if index exists
	req := esapi.IndicesExistsRequest{
		Index: []string{indexName},
	}

	res, err := req.Do(es.ctx, es.client)
	if err != nil {
		return fmt.Errorf("failed to check index existence: %w", err)
	}
	defer res.Body.Close()

	// If index exists, return
	if res.StatusCode == 200 {
		return nil
	}

	// Create index with mapping
	mapping := map[string]interface{}{
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"id": map[string]interface{}{
					"type": "integer",
				},
				"title": map[string]interface{}{
					"type":     "text",
					"analyzer": "standard",
				},
				"content": map[string]interface{}{
					"type":     "text",
					"analyzer": "standard",
				},
				"tags": map[string]interface{}{
					"type": "keyword",
				},
			},
		},
	}

	mappingJSON, err := json.Marshal(mapping)
	if err != nil {
		return fmt.Errorf("failed to marshal index mapping: %w", err)
	}

	createReq := esapi.IndicesCreateRequest{
		Index: indexName,
		Body:  bytes.NewReader(mappingJSON),
	}

	createRes, err := createReq.Do(es.ctx, es.client)
	if err != nil {
		return fmt.Errorf("failed to create index: %w", err)
	}
	defer createRes.Body.Close()

	if createRes.IsError() {
		return fmt.Errorf("failed to create index: %s", createRes.String())
	}

	log.Printf("Created Elasticsearch index: %s", indexName)
	return nil
}

// IndexPost indexes a post in Elasticsearch
func (es *ElasticsearchClient) IndexPost(post *model.Post) error {
	esPost := post.ToElasticsearchPost()

	data, err := json.Marshal(esPost)
	if err != nil {
		return fmt.Errorf("failed to marshal post for indexing: %w", err)
	}

	req := esapi.IndexRequest{
		Index:      "posts",
		DocumentID: fmt.Sprintf("%d", post.ID),
		Body:       bytes.NewReader(data),
		Refresh:    "true", // Make the document immediately searchable
	}

	res, err := req.Do(es.ctx, es.client)
	if err != nil {
		return fmt.Errorf("failed to index post: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("failed to index post: %s", res.String())
	}

	return nil
}

// SearchPosts searches for posts using a match query
func (es *ElasticsearchClient) SearchPosts(query string) ([]*model.Post, error) {
	// Build the search query
	searchQuery := map[string]interface{}{
		"query": map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":  query,
				"fields": []string{"title", "content"},
				"type":   "best_fields",
			},
		},
		"sort": []map[string]interface{}{
			{
				"id": map[string]interface{}{
					"order": "desc",
				},
			},
		},
	}

	queryJSON, err := json.Marshal(searchQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal search query: %w", err)
	}

	req := esapi.SearchRequest{
		Index: []string{"posts"},
		Body:  bytes.NewReader(queryJSON),
	}

	res, err := req.Do(es.ctx, es.client)
	if err != nil {
		return nil, fmt.Errorf("failed to search posts: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("search error: %s", res.String())
	}

	// Parse the response
	var searchResult map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&searchResult); err != nil {
		return nil, fmt.Errorf("failed to decode search response: %w", err)
	}

	hits, ok := searchResult["hits"].(map[string]interface{})
	if !ok {
		return []*model.Post{}, nil
	}

	hitsList, ok := hits["hits"].([]interface{})
	if !ok {
		return []*model.Post{}, nil
	}

	var posts []*model.Post
	for _, hit := range hitsList {
		hitMap, ok := hit.(map[string]interface{})
		if !ok {
			continue
		}

		source, ok := hitMap["_source"].(map[string]interface{})
		if !ok {
			continue
		}

		// Convert source to Post
		sourceJSON, err := json.Marshal(source)
		if err != nil {
			continue
		}

		var esPost model.ElasticsearchPost
		if err := json.Unmarshal(sourceJSON, &esPost); err != nil {
			continue
		}

		post := &model.Post{
			ID:      esPost.ID,
			Title:   esPost.Title,
			Content: esPost.Content,
			Tags:    esPost.Tags,
		}

		posts = append(posts, post)
	}

	return posts, nil
}

// FindRelatedPosts finds posts with similar tags using bool query
func (es *ElasticsearchClient) FindRelatedPosts(postID int, tags []string, limit int) ([]*model.Post, error) {
	if len(tags) == 0 {
		return []*model.Post{}, nil
	}

	// Build bool query with should clause for tags
	shouldClauses := make([]map[string]interface{}, len(tags))
	for i, tag := range tags {
		shouldClauses[i] = map[string]interface{}{
			"term": map[string]interface{}{
				"tags": tag,
			},
		}
	}

	searchQuery := map[string]interface{}{
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"should": shouldClauses,
				"must_not": []map[string]interface{}{
					{
						"term": map[string]interface{}{
							"id": postID,
						},
					},
				},
				"minimum_should_match": 1,
			},
		},
		"size": limit,
		"sort": []map[string]interface{}{
			{
				"_score": map[string]interface{}{
					"order": "desc",
				},
			},
		},
	}

	queryJSON, err := json.Marshal(searchQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal related posts query: %w", err)
	}

	req := esapi.SearchRequest{
		Index: []string{"posts"},
		Body:  bytes.NewReader(queryJSON),
	}

	res, err := req.Do(es.ctx, es.client)
	if err != nil {
		return nil, fmt.Errorf("failed to search related posts: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("related posts search error: %s", res.String())
	}

	// Parse the response (similar to SearchPosts)
	var searchResult map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&searchResult); err != nil {
		return nil, fmt.Errorf("failed to decode related posts response: %w", err)
	}

	hits, ok := searchResult["hits"].(map[string]interface{})
	if !ok {
		return []*model.Post{}, nil
	}

	hitsList, ok := hits["hits"].([]interface{})
	if !ok {
		return []*model.Post{}, nil
	}

	var posts []*model.Post
	for _, hit := range hitsList {
		hitMap, ok := hit.(map[string]interface{})
		if !ok {
			continue
		}

		source, ok := hitMap["_source"].(map[string]interface{})
		if !ok {
			continue
		}

		sourceJSON, err := json.Marshal(source)
		if err != nil {
			continue
		}

		var esPost model.ElasticsearchPost
		if err := json.Unmarshal(sourceJSON, &esPost); err != nil {
			continue
		}

		post := &model.Post{
			ID:      esPost.ID,
			Title:   esPost.Title,
			Content: esPost.Content,
			Tags:    esPost.Tags,
		}

		posts = append(posts, post)
	}

	return posts, nil
}

// DeletePost removes a post from the Elasticsearch index
func (es *ElasticsearchClient) DeletePost(postID int) error {
	req := esapi.DeleteRequest{
		Index:      "posts",
		DocumentID: fmt.Sprintf("%d", postID),
		Refresh:    "true",
	}

	res, err := req.Do(es.ctx, es.client)
	if err != nil {
		return fmt.Errorf("failed to delete post from index: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() && res.StatusCode != 404 {
		return fmt.Errorf("failed to delete post from index: %s", res.String())
	}

	return nil
}

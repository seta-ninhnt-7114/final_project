package database

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"blog-system/config"
	"blog-system/internal/model"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	_ "github.com/lib/pq"
)

// PostgresDB wraps the database connection
type PostgresDB struct {
	db *sqlx.DB
}

// NewPostgresDB creates a new PostgreSQL database connection
func NewPostgresDB(cfg *config.DatabaseConfig) (*PostgresDB, error) {
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName)

	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	// Test the connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.Println("Successfully connected to PostgreSQL database")
	return &PostgresDB{db: db}, nil
}

// Close closes the database connection
func (p *PostgresDB) Close() error {
	return p.db.Close()
}

// CreatePost creates a new post with transaction support for activity logging
func (p *PostgresDB) CreatePost(req *model.CreatePostRequest) (*model.Post, error) {
	tx, err := p.db.Beginx()
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Insert the post
	query := `
		INSERT INTO posts (title, content, tags)
		VALUES ($1, $2, $3)
		RETURNING id, title, content, tags, created_at, updated_at`

	var post model.Post
	err = tx.QueryRowx(query, req.Title, req.Content, pq.Array(req.Tags)).StructScan(&post)
	if err != nil {
		return nil, fmt.Errorf("failed to create post: %w", err)
	}

	// Insert activity log
	logQuery := `
		INSERT INTO activity_logs (action, post_id)
		VALUES ($1, $2)`

	_, err = tx.Exec(logQuery, "new_post", post.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to create activity log: %w", err)
	}

	// Commit the transaction
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return &post, nil
}

// GetPostByID retrieves a post by its ID
func (p *PostgresDB) GetPostByID(id int) (*model.Post, error) {
	query := `
		SELECT id, title, content, tags, created_at, updated_at
		FROM posts
		WHERE id = $1`

	var post model.Post
	err := p.db.QueryRowx(query, id).StructScan(&post)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("post not found")
		}
		return nil, fmt.Errorf("failed to get post: %w", err)
	}

	return &post, nil
}

// UpdatePost updates an existing post
func (p *PostgresDB) UpdatePost(id int, req *model.UpdatePostRequest) (*model.Post, error) {
	// Build dynamic query based on provided fields
	setParts := []string{}
	args := []interface{}{}
	argIndex := 1

	if req.Title != nil {
		setParts = append(setParts, fmt.Sprintf("title = $%d", argIndex))
		args = append(args, *req.Title)
		argIndex++
	}

	if req.Content != nil {
		setParts = append(setParts, fmt.Sprintf("content = $%d", argIndex))
		args = append(args, *req.Content)
		argIndex++
	}

	if req.Tags != nil {
		setParts = append(setParts, fmt.Sprintf("tags = $%d", argIndex))
		args = append(args, pq.Array(req.Tags))
		argIndex++
	}

	if len(setParts) == 0 {
		return nil, fmt.Errorf("no fields to update")
	}

	// Add the ID parameter
	args = append(args, id)

	query := fmt.Sprintf(`
		UPDATE posts
		SET %s
		WHERE id = $%d
		RETURNING id, title, content, tags, created_at, updated_at`,
		fmt.Sprintf("%s", fmt.Sprintf("%s", fmt.Sprintf("%s", setParts[0]))),
		argIndex)

	// Handle multiple setParts
	if len(setParts) > 1 {
		setClause := setParts[0]
		for i := 1; i < len(setParts); i++ {
			setClause += ", " + setParts[i]
		}
		query = fmt.Sprintf(`
			UPDATE posts
			SET %s
			WHERE id = $%d
			RETURNING id, title, content, tags, created_at, updated_at`,
			setClause, argIndex)
	}

	var post model.Post
	err := p.db.QueryRowx(query, args...).StructScan(&post)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("post not found")
		}
		return nil, fmt.Errorf("failed to update post: %w", err)
	}

	return &post, nil
}

// SearchPostsByTag searches posts by tag using GIN index
func (p *PostgresDB) SearchPostsByTag(tag string) ([]*model.Post, error) {
	query := `
		SELECT id, title, content, tags, created_at, updated_at
		FROM posts
		WHERE tags @> ARRAY[$1]
		ORDER BY created_at DESC`

	rows, err := p.db.Queryx(query, tag)
	if err != nil {
		return nil, fmt.Errorf("failed to search posts by tag: %w", err)
	}
	defer rows.Close()

	var posts []*model.Post
	for rows.Next() {
		var post model.Post
		if err := rows.StructScan(&post); err != nil {
			return nil, fmt.Errorf("failed to scan post: %w", err)
		}
		posts = append(posts, &post)
	}

	return posts, nil
}

// GetRelatedPosts finds posts with similar tags, excluding the current post
func (p *PostgresDB) GetRelatedPosts(postID int, tags []string, limit int) ([]*model.Post, error) {
	if len(tags) == 0 {
		return []*model.Post{}, nil
	}

	query := `
		SELECT id, title, content, tags, created_at, updated_at
		FROM posts
		WHERE id != $1 AND tags && $2
		ORDER BY created_at DESC
		LIMIT $3`

	rows, err := p.db.Queryx(query, postID, pq.Array(tags), limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get related posts: %w", err)
	}
	defer rows.Close()

	var posts []*model.Post
	for rows.Next() {
		var post model.Post
		if err := rows.StructScan(&post); err != nil {
			return nil, fmt.Errorf("failed to scan related post: %w", err)
		}
		posts = append(posts, &post)
	}

	return posts, nil
}

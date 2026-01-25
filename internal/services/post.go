package services

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"regexp"

	"github.com/Michaelpalacce/ReplacedBy/internal/models"
)

type PostService struct {
	log *slog.Logger
	db  *sql.DB
}

func NewPostService(log *slog.Logger, db *sql.DB) *PostService {
	return &PostService{
		log: log.With("service", "post"),
		db:  db,
	}
}

// ValidatePost makes sure that the message doesn't contain any weird characters and the selected country, job and sector exists
func (s *PostService) ValidatePost(post *models.Post) error {
	if post.Message != "" {
		messageRegex := regexp.MustCompile(`^[a-zA-Z0-9,.!?\s]*$`)
		if !messageRegex.MatchString(post.Message) {
			return errors.New("message contains invalid characters")
		}
		if len(post.Message) > 100 {
			return errors.New("message cannot be more than 100 characters")
		}
	}

	if post.Name != "" {
		messageRegex := regexp.MustCompile(`^[a-zA-Z0-9,.!?\s]*$`)
		if !messageRegex.MatchString(post.Name) {
			return errors.New("name contains invalid characters")
		}
		if len(post.Message) > 64 {
			return errors.New("message cannot be more than 64 characters")
		}
	}

	if exists, err := models.DoesSectorExist(s.db, post.SectorID); err != nil || !exists {
		if err != nil {
			return fmt.Errorf("failed to validate sector: %w", err)
		}

		return errors.New("invalid sector ID")
	}

	if exists, err := models.DoesJobExistInSector(s.db, post.SectorID, post.JobID); err != nil || !exists {
		if err != nil {
			return fmt.Errorf("failed to validate job: %w", err)
		}

		return errors.New("invalid job ID for the selected sector")
	}

	if post.CountryID != 0 {
		if exists, err := models.CountryExists(s.db, post.CountryID); err != nil || !exists {
			if err != nil {
				return fmt.Errorf("failed to validate country: %w", err)
			}

			return errors.New("invalid country ID")
		}
	}

	return nil
}

// CreatePost will insert a new post. By default new posts are not approved to be shown.
// Only insert the post if message content is provided
func (s *PostService) CreatePost(post *models.Post) (models.Post, error) {
	post.Approved = false

	tx, err := s.db.Begin()
	if err != nil {
		s.log.Error("failed to begin transaction", "err", err)
		return models.Post{}, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		} else if err != nil {
			tx.Rollback()
		} else {
			err = tx.Commit()
		}
	}()

	if post.Message != "" {
		res, err := tx.Exec(
			"INSERT INTO posts (name, country_id, sector_id, job_id, post, approved) VALUES (?, ?, ?, ?, ?, ?)",
			post.Name,
			sql.NullInt64{Int64: int64(post.CountryID), Valid: post.CountryID != 0},
			post.SectorID,
			post.JobID,
			post.Message,
			post.Approved,
		)
		if err != nil {
			s.log.Error("failed to create post", "err", err)
			return models.Post{}, fmt.Errorf("failed to create post: %w", err)
		}

		id, err := res.LastInsertId()
		if err != nil {
			s.log.Error("failed to get last insert ID", "err", err)
			return models.Post{}, fmt.Errorf("failed to get last insert ID: %w", err)
		}
		post.ID = fmt.Sprintf("%d", id)
	}

	_, err = tx.Exec("UPDATE sectors SET hit_counter = hit_counter + 1 WHERE id = ?", post.SectorID)
	if err != nil {
		s.log.Error("failed to update sector counter", "sector_id", post.SectorID, "err", err)
		return models.Post{}, fmt.Errorf("failed to update sector counter: %w", err)
	}

	_, err = tx.Exec("UPDATE jobs SET hit_counter = hit_counter + 1 WHERE id = ?", post.JobID)
	if err != nil {
		s.log.Error("failed to update job counter", "job_id", post.JobID, "err", err)
		return models.Post{}, fmt.Errorf("failed to update job counter: %w", err)
	}

	if post.CountryID != 0 {
		_, err = tx.Exec("UPDATE countries SET hit_counter = hit_counter + 1 WHERE id = ?", post.CountryID)
		if err != nil {
			s.log.Error("failed to update country counter", "country_id", post.CountryID, "err", err)
			return models.Post{}, fmt.Errorf("failed to update country counter: %w", err)
		}
	}

	s.log.Info("New post created and counters updated", "post_id", post.ID)
	return *post, nil
}

func (s *PostService) GetApprovedPosts(page, limit int) ([]models.Post, int, error) {
	var total int
	err := s.db.QueryRow("SELECT COUNT(*) FROM posts WHERE approved = ?", true).Scan(&total)
	if err != nil {
		s.log.Error("failed to get total approved posts", "err", err)
		return nil, 0, err
	}

	offset := (page - 1) * limit
	query := `
		SELECT 
			p.id, p.name, p.post, p.approved,
			c.name as countryName,
			s.name as sectorName,
			j.title as jobTitle
		FROM 
			posts p
		LEFT JOIN 
			countries c ON p.country_id = c.id
		JOIN 
			sectors s ON p.sector_id = s.id
		JOIN 
			jobs j ON p.job_id = j.id
		WHERE 
			p.approved = ?
		ORDER BY 
			p.created_at DESC
		LIMIT ? OFFSET ?
	`
	rows, err := s.db.Query(query, true, limit, offset)
	if err != nil {
		s.log.Error("failed to get approved posts", "err", err)
		return nil, 0, err
	}
	defer rows.Close()

	var posts []models.Post
	for rows.Next() {
		var post models.Post
		var countryName, sectorName, jobTitle sql.NullString

		if err := rows.Scan(
			&post.ID, &post.Name, &post.Message, &post.Approved,
			&countryName, &sectorName, &jobTitle,
		); err != nil {
			s.log.Error("failed to scan post row", "err", err)
			return nil, 0, err
		}
		if countryName.Valid {
			post.CountryName = countryName.String
		}
		if sectorName.Valid {
			post.SectorName = sectorName.String
		}
		if jobTitle.Valid {
			post.JobTitle = jobTitle.String
		}

		posts = append(posts, post)
	}

	return posts, total, nil
}

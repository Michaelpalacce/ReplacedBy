CREATE TABLE IF NOT EXISTS posts (
    id INT AUTO_INCREMENT PRIMARY KEY,
    sector_id INT NOT NULL,
    job_id INT NOT NULL,
    country_id INT NOT NULL,
    name VARCHAR(100) NOT NULL,
    post VARCHAR(350) NOT NULL,
    approved BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    -- Foreign Key Constraints
    CONSTRAINT fk_post_sector FOREIGN KEY (sector_id) REFERENCES sectors(id) ON DELETE CASCADE,
    CONSTRAINT fk_post_job FOREIGN KEY (job_id) REFERENCES jobs(id) ON DELETE CASCADE,
    CONSTRAINT fk_post_country FOREIGN KEY (country_id) REFERENCES countries(id) ON DELETE CASCADE,
    
    -- Performance Indexes
    INDEX idx_approved (approved),
    INDEX idx_sector (sector_id),
    INDEX idx_job (job_id),
    INDEX idx_country (country_id)
) ENGINE=InnoDB;

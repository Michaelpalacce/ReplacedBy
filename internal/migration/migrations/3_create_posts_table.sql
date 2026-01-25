CREATE TABLE IF NOT EXISTS posts (
    id INT AUTO_INCREMENT PRIMARY KEY,
    sector_id INT NOT NULL,
    job_id INT NOT NULL,
    country_id INT NOT NULL,
    name VARCHAR(100),
    post VARCHAR(350),
    approved BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT fk_post_sector FOREIGN KEY (sector_id) REFERENCES sectors(id) ON DELETE CASCADE,
    CONSTRAINT fk_post_job FOREIGN KEY (job_id) REFERENCES jobs(id) ON DELETE CASCADE,
    
    INDEX idx_approved (approved),
    INDEX idx_sector (sector_id),
    INDEX idx_job (job_id)
) ENGINE=InnoDB;

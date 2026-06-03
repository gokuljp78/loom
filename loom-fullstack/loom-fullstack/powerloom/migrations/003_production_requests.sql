CREATE TABLE IF NOT EXISTS production_requests (
    id INT AUTO_INCREMENT PRIMARY KEY,
    worker_id INT NOT NULL,
    loom_id INT NOT NULL,
    loom_no INT NOT NULL,
    saree_count INT NOT NULL,
    production_date DATE NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    manager_remarks TEXT NULL,
    reviewed_at DATETIME NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_pr_worker FOREIGN KEY (worker_id) REFERENCES workers(id) ON DELETE CASCADE,
    CONSTRAINT fk_pr_loom FOREIGN KEY (loom_id) REFERENCES looms(id) ON DELETE CASCADE,
    CONSTRAINT chk_pr_status CHECK (status IN ('pending', 'approved', 'rejected'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

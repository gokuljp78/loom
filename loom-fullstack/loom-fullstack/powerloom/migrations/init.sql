CREATE TABLE IF NOT EXISTS workers (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    admission_status VARCHAR(20) NOT NULL DEFAULT 'admitted',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(255) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    role VARCHAR(50) NOT NULL,
    worker_id INT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_users_worker FOREIGN KEY (worker_id) REFERENCES workers(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS looms (
    id INT AUTO_INCREMENT PRIMARY KEY,
    loom_no INT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT chk_loom_no CHECK (loom_no BETWEEN 1 AND 6),
    UNIQUE KEY uk_loom_no (loom_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS worker_looms (
    id INT AUTO_INCREMENT PRIMARY KEY,
    worker_id INT NOT NULL,
    loom_id INT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uk_worker_loom (worker_id, loom_id),
    CONSTRAINT fk_wl_worker FOREIGN KEY (worker_id) REFERENCES workers(id) ON DELETE CASCADE,
    CONSTRAINT fk_wl_loom FOREIGN KEY (loom_id) REFERENCES looms(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS attendance (
    id INT AUTO_INCREMENT PRIMARY KEY,
    worker_id INT NOT NULL,
    date DATE NOT NULL,
    present TINYINT(1) NOT NULL DEFAULT 1,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uk_attendance (worker_id, date),
    CONSTRAINT fk_att_worker FOREIGN KEY (worker_id) REFERENCES workers(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS points (
    id INT AUTO_INCREMENT PRIMARY KEY,
    worker_id INT NOT NULL,
    points INT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_points_worker FOREIGN KEY (worker_id) REFERENCES workers(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS production (
    id INT AUTO_INCREMENT PRIMARY KEY,
    worker_id INT NOT NULL,
    date DATE NOT NULL,
    count INT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_prod_worker FOREIGN KEY (worker_id) REFERENCES workers(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS loom_month (
    id INT AUTO_INCREMENT PRIMARY KEY,
    loom_id INT NOT NULL,
    month_start DATE NOT NULL,
    month_end DATE NULL,
    warp_total INT NOT NULL DEFAULT 0,
    upcoming_warp_total INT NULL,
    upcoming_price INT NULL,
    upcoming_start DATE NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_lm_loom FOREIGN KEY (loom_id) REFERENCES looms(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS loom_price_slab (
    id INT AUTO_INCREMENT PRIMARY KEY,
    loom_month_id INT NOT NULL,
    saree_from INT NOT NULL,
    saree_to INT NOT NULL,
    price INT NOT NULL,
    CONSTRAINT fk_lps_month FOREIGN KEY (loom_month_id) REFERENCES loom_month(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS worker_production (
    id INT AUTO_INCREMENT PRIMARY KEY,
    worker_id INT NOT NULL,
    loom_id INT NOT NULL,
    loom_month_id INT NOT NULL,
    saree_count INT NOT NULL,
    production_date DATE NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_wp_worker FOREIGN KEY (worker_id) REFERENCES workers(id) ON DELETE CASCADE,
    CONSTRAINT fk_wp_loom FOREIGN KEY (loom_id) REFERENCES looms(id) ON DELETE CASCADE,
    CONSTRAINT fk_wp_month FOREIGN KEY (loom_month_id) REFERENCES loom_month(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

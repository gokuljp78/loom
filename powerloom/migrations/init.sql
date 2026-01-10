CREATE TABLE IF NOT EXISTS users (
	id SERIAL PRIMARY KEY,
	username TEXT UNIQUE NOT NULL,
	password TEXT NOT NULL,
	role TEXT NOT NULL,
	worker_id REFERENCES workers(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS workers (
	id SERIAL PRIMARY KEY,
	name TEXT NOT NULL,
);
CREATE TABLE looms (
	id SERIAL PRIMARY KEY,
	loom_no INT NOT NULL CHECK (loom_no BETWEEN 1 AND 6)
);
CREATE TABLE worker_looms (
	id SERIAL PRIMARY KEY,
	worker_id INT NOT NULL REFERENCES workers(id) ON DELETE CASCADE,
	loom_id INT NOT NULL REFERENCES looms(id) ON DELETE CASCADE,
	UNIQUE (worker_id, loom_id)
);
CREATE TABLE IF NOT EXISTS attendance (
	worker_id INTEGER,
	date DATE,
	present BOOLEAN
);

CREATE TABLE IF NOT EXISTS points (
	id SERIAL PRIMARY KEY,
	worker_id INTEGER,
	points INTEGER,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS production (
	id SERIAL PRIMARY KEY,
	worker_id INTEGER,
	date DATE,
	count INTEGER,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE loom_month (
    id SERIAL PRIMARY KEY,
    loom_no INT NOT NULL,
    month_start DATE NOT NULL,
    month_end DATE, -- NULL until next month starts
    created_at TIMESTAMP DEFAULT NOW()
);
CREATE TABLE loom_price_slab (
    id SERIAL PRIMARY KEY,
    loom_month_id INT REFERENCES loom_month(id) ON DELETE CASCADE,
    saree_from INT NOT NULL,
    saree_to INT NOT NULL,
    price INT NOT NULL
);
CREATE TABLE worker_production (
    id SERIAL PRIMARY KEY,
    worker_id INT NOT NULL,
	loom_id INT NOT NULL REFERENCES looms(id),
    loom_month_id INT NOT NULL REFERENCES loom_month(id) ON DELETE CASCADE,
    saree_count INT NOT NULL,
    production_date DATE NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS cards (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    word VARCHAR(128) NOT NULL,
    image_data LONGTEXT NOT NULL,
    review_interval INT UNSIGNED NOT NULL DEFAULT 1,
    next_review DATE NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    last_reviewed_at DATETIME NULL,
    INDEX idx_cards_next_review (next_review)
);

CREATE TABLE IF NOT EXISTS review_logs (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    card_id BIGINT UNSIGNED NOT NULL,
    rating ENUM('known', 'vague', 'unknown') NOT NULL,
    interval_before INT UNSIGNED NOT NULL,
    interval_after INT UNSIGNED NOT NULL,
    reviewed_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_review_logs_card_id (card_id),
    CONSTRAINT fk_review_logs_card_id
        FOREIGN KEY (card_id) REFERENCES cards(id)
        ON DELETE CASCADE
);
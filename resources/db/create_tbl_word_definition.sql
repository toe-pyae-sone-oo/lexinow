CREATE TABLE tbl_word_definition(
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    word CHAR(100) NOT NULL,
    title TEXT,
    definition TEXT,
    synonyms TEXT NOT NULL,
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,
    INDEX idx_word (word)
) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
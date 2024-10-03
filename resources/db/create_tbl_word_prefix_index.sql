CREATE TABLE tbl_word_prefix_index(
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    prefix CHAR(100) NOT NULL,
    word CHAR(100) NOT NULL,
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,
    UNIQUE INDEX idx_prefix_word (prefix, word)
) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE TABLE tbl_dictionary_index(
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    index_word CHAR(10) NOT NULL,
    word CHAR(100) NOT NULL,
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,
    INDEX idx_word_index (index_word)
) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
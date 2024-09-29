CREATE TABLE tbl_dictionary_index(
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    word_index CHAR(10) NOT NULL,
    word CHAR(100) NOT NULL,
    INDEX idx_word_index (word_index)
);
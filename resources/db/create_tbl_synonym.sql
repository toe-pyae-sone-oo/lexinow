CREATE TABLE tbl_synonym(
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    word CHAR(100) NOT NULL,
    synonym CHAR(100) NOT NULL,
    INDEX idx_word (word)
);
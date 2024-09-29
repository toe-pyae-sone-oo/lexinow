CREATE TABLE tbl_synonym(
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    word CHAR(100),
    synonym CHAR(100),
    INDEX idx_word (word)
);
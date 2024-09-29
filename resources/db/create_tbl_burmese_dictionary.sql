CREATE TABLE tbl_burmese_dictionary(
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    word CHAR(100) NOT NULL,
    title TEXT,
    definition TEXT,
    UNIQUE INDEX idx_word (word)
);
CREATE TABLE tbl_account(
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    external_id CHAR(50),
    username CHAR(100),
    email CHAR(100),
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,
    UNIQUE idx_email (email),
    UNIQUE idx_external_id (external_id)
) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
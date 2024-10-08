CREATE TABLE tbl_account(
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    uuid CHAR(50),
    username CHAR(100),
    email CHAR(100),
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,
    UNIQUE idx_email (email),
    UNIQUE idx_uuid (uuid)
) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
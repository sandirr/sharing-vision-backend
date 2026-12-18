-- Soal Database no. 1: membuat tabel secara manual.
-- Hasilnya sama dengan migrasi di folder migrations/. Tabel sengaja dibiarkan kosong.
CREATE DATABASE IF NOT EXISTS article CHARACTER SET utf8mb4;
USE article;

CREATE TABLE posts (
    id           INT          NOT NULL AUTO_INCREMENT PRIMARY KEY,
    title        VARCHAR(200) NOT NULL,
    content      TEXT         NOT NULL,
    category     VARCHAR(100) NOT NULL,
    created_date TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_date TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    status       VARCHAR(100) NOT NULL COMMENT 'publish | draft | thrash'
);

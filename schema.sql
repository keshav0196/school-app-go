CREATE DATABASE IF NOT EXISTS db_school
  CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE db_school;

CREATE TABLE IF NOT EXISTS majors (
  id INT AUTO_INCREMENT PRIMARY KEY,
  name VARCHAR(50) NOT NULL UNIQUE
);

INSERT IGNORE INTO majors (id, name) VALUES
  (1, 'Informatics'),
  (2, 'Information Systems'),
  (3, 'Computer Science');

CREATE TABLE IF NOT EXISTS students (
  id INT AUTO_INCREMENT PRIMARY KEY,
  nim VARCHAR(30) NOT NULL,
  name VARCHAR(100) NOT NULL,
  major_id INT NOT NULL,
  CONSTRAINT fk_students_major FOREIGN KEY (major_id)
    REFERENCES majors(id) ON DELETE RESTRICT
);

INSERT INTO students (nim, name, major_id)
SELECT '2301001', 'Andi Pratama', 1
WHERE NOT EXISTS (SELECT 1 FROM students WHERE nim = '2301001');
INSERT INTO students (nim, name, major_id)
SELECT '2301002', 'Siti Rahma', 2
WHERE NOT EXISTS (SELECT 1 FROM students WHERE nim = '2301002');
INSERT INTO students (nim, name, major_id)
SELECT '2301003', 'Budi Santoso', 1
WHERE NOT EXISTS (SELECT 1 FROM students WHERE nim = '2301003');
INSERT INTO students (nim, name, major_id)
SELECT '2301004', 'Dewi Lestari', 3
WHERE NOT EXISTS (SELECT 1 FROM students WHERE nim = '2301004');

CREATE TABLE IF NOT EXISTS users (
  id INT AUTO_INCREMENT PRIMARY KEY,
  username VARCHAR(50) NOT NULL UNIQUE,
  password VARCHAR(255) NOT NULL,
  role ENUM('admin', 'staff') NOT NULL DEFAULT 'staff'
);

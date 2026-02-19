-- --------------------------------------------------------
-- Host:                         127.0.0.1
-- Server version:               8.0.30 - MySQL Community Server - GPL
-- Server OS:                    Win64
-- HeidiSQL Version:             12.1.0.6537
-- --------------------------------------------------------

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET NAMES utf8 */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;


-- Dumping database structure for db_pariwisata_bengkulu
CREATE DATABASE IF NOT EXISTS `db_pariwisata_bengkulu` /*!40100 DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci */ /*!80016 DEFAULT ENCRYPTION='N' */;
USE `db_pariwisata_bengkulu`;

-- Dumping structure for table db_pariwisata_bengkulu.destinasi
CREATE TABLE IF NOT EXISTS `destinasi` (
  `id` int NOT NULL AUTO_INCREMENT,
  `nama_wisata` varchar(100) NOT NULL,
  `deskripsi` text NOT NULL,
  `alamat` text,
  `harga_tiket` decimal(10,2) DEFAULT '0.00',
  `jam_buka` varchar(50) DEFAULT NULL,
  `latitude` decimal(10,8) DEFAULT NULL,
  `longitude` decimal(11,8) DEFAULT NULL,
  `rating_rata_rata` float DEFAULT '0',
  `kategori_id` int DEFAULT NULL,
  `foto_url` varchar(255) DEFAULT NULL,
  `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `kategori_id` (`kategori_id`),
  CONSTRAINT `destinasi_ibfk_1` FOREIGN KEY (`kategori_id`) REFERENCES `kategori` (`id`) ON DELETE SET NULL
) ENGINE=InnoDB AUTO_INCREMENT=6 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;


-- Dumping structure for table db_pariwisata_bengkulu.destinasi_kategori
CREATE TABLE IF NOT EXISTS `destinasi_kategori` (
  `id` int NOT NULL AUTO_INCREMENT,
  `destinasi_id` int NOT NULL,
  `kategori_id` int NOT NULL,
  PRIMARY KEY (`id`),
  KEY `fk_destinasi_baru` (`destinasi_id`),
  KEY `fk_kategori_baru` (`kategori_id`),
  CONSTRAINT `fk_destinasi_baru` FOREIGN KEY (`destinasi_id`) REFERENCES `destinasi` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_kategori_baru` FOREIGN KEY (`kategori_id`) REFERENCES `kategori` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB AUTO_INCREMENT=6 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;


-- Dumping structure for table db_pariwisata_bengkulu.kategori
CREATE TABLE IF NOT EXISTS `kategori` (
  `id` int NOT NULL AUTO_INCREMENT,
  `nama_kategori` varchar(50) NOT NULL,
  `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=6 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;


-- Dumping structure for table db_pariwisata_bengkulu.ulasan
CREATE TABLE IF NOT EXISTS `ulasan` (
  `id` int NOT NULL AUTO_INCREMENT,
  `destinasi_id` int NOT NULL,
  `nama_user` varchar(100) DEFAULT 'Anonim',
  `rating` int DEFAULT NULL,
  `komentar` text,
  `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `destinasi_id` (`destinasi_id`),
  CONSTRAINT `ulasan_ibfk_1` FOREIGN KEY (`destinasi_id`) REFERENCES `destinasi` (`id`) ON DELETE CASCADE,
  CONSTRAINT `ulasan_chk_1` CHECK (((`rating` >= 1) and (`rating` <= 5)))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;


-- Dumping structure for view db_pariwisata_bengkulu.view_wisata_ai
-- Creating temporary table to overcome VIEW dependency errors
CREATE TABLE `view_wisata_ai` (
	`id` INT(10) NOT NULL,
	`nama_wisata` VARCHAR(100) NOT NULL COLLATE 'utf8mb4_0900_ai_ci',
	`deskripsi` TEXT NOT NULL COLLATE 'utf8mb4_0900_ai_ci',
	`rating_rata_rata` FLOAT NULL,
	`harga_tiket` DECIMAL(10,2) NULL,
	`jam_buka` VARCHAR(50) NULL COLLATE 'utf8mb4_0900_ai_ci',
	`alamat` TEXT NULL COLLATE 'utf8mb4_0900_ai_ci',
	`foto_url` VARCHAR(255) NULL COLLATE 'utf8mb4_0900_ai_ci',
	`latitude` DECIMAL(10,8) NULL,
	`longitude` DECIMAL(11,8) NULL,
	`list_kategori` TEXT NULL COLLATE 'utf8mb4_0900_ai_ci'
) ENGINE=MyISAM;

-- Dumping structure for view db_pariwisata_bengkulu.view_wisata_ai
-- Removing temporary table and create final VIEW structure
DROP TABLE IF EXISTS `view_wisata_ai`;
CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `view_wisata_ai` AS select `d`.`id` AS `id`,`d`.`nama_wisata` AS `nama_wisata`,`d`.`deskripsi` AS `deskripsi`,`d`.`rating_rata_rata` AS `rating_rata_rata`,`d`.`harga_tiket` AS `harga_tiket`,`d`.`jam_buka` AS `jam_buka`,`d`.`alamat` AS `alamat`,`d`.`foto_url` AS `foto_url`,`d`.`latitude` AS `latitude`,`d`.`longitude` AS `longitude`,group_concat(`k`.`nama_kategori` separator ', ') AS `list_kategori` from ((`destinasi` `d` left join `destinasi_kategori` `dk` on((`d`.`id` = `dk`.`destinasi_id`))) left join `kategori` `k` on((`dk`.`kategori_id` = `k`.`id`))) group by `d`.`id`;


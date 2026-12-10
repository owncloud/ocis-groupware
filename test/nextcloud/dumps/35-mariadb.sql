/*M!999999\- enable the sandbox mode */ 

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!40101 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;
DROP TABLE IF EXISTS `oc_users`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `oc_users` (
  `uid` varchar(64) NOT NULL DEFAULT '',
  `displayname` varchar(64) DEFAULT NULL,
  `password` varchar(255) NOT NULL DEFAULT '',
  `uid_lower` varchar(64) DEFAULT '',
  PRIMARY KEY (`uid`),
  KEY `user_uid_lower` (`uid_lower`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `oc_users` WRITE;
/*!40000 ALTER TABLE `oc_users` DISABLE KEYS */;
INSERT INTO `oc_users` VALUES ('admin',NULL,'3|$argon2id$v=19$m=65536,t=4,p=1$OE53WGM5YnpWMUFDSGUwZw$d36hwTsFGvjjUevlh9BPYs3i/OcIZp8Qzu0wGlBQDYI','admin');
INSERT INTO `oc_users` VALUES ('alice','Alice','3|$argon2id$v=19$m=65536,t=4,p=1$SXloSEZnSWVTZUNCZWY1bw$A4nds0h3Pf+sxYhQr6+Ot1hp7hQ+XxWNbR83JXtoaTA','alice');
INSERT INTO `oc_users` VALUES ('bob','Bob','3|$argon2id$v=19$m=65536,t=4,p=1$U1NEdjBOYURHR3hXTlFPNw$gzQPYEkjf4P1WHmoJQ1JIIcv/4qXFDo9pcBVQVmYfNw','bob');
INSERT INTO `oc_users` VALUES ('carol','Carol','3|$argon2id$v=19$m=65536,t=4,p=1$eWpOc2tUV053V3RPZ3h2dA$XY9vY0oI3eYcApnGwIv/yBppO1AIt8uHrZmEbVpn2II','carol');
INSERT INTO `oc_users` VALUES ('dave','Dave','3|$argon2id$v=19$m=65536,t=4,p=1$SVMzSExDT3lJSUZOcmFXaA$m/ivUmZSe4aw0t21Aotsieec7qhzS3i71pupFaIgNLg','dave');
/*!40000 ALTER TABLE `oc_users` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `oc_accounts`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `oc_accounts` (
  `uid` varchar(64) NOT NULL DEFAULT '',
  `data` longtext NOT NULL DEFAULT '',
  PRIMARY KEY (`uid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `oc_accounts` WRITE;
/*!40000 ALTER TABLE `oc_accounts` DISABLE KEYS */;
INSERT INTO `oc_accounts` VALUES ('admin','{\"displayname\":{\"value\":\"admin\",\"scope\":\"v2-federated\",\"verified\":\"0\"},\"address\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"website\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"email\":{\"value\":null,\"scope\":\"v2-federated\",\"verified\":\"0\"},\"avatar\":{\"scope\":\"v2-federated\"},\"phone\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"twitter\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"bluesky\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"fediverse\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"organisation\":{\"value\":\"\",\"scope\":\"v2-local\"},\"role\":{\"value\":\"\",\"scope\":\"v2-local\"},\"headline\":{\"value\":\"\",\"scope\":\"v2-local\"},\"biography\":{\"value\":\"\",\"scope\":\"v2-local\"},\"birthdate\":{\"value\":\"\",\"scope\":\"v2-local\"},\"profile_enabled\":{\"value\":\"1\"},\"pronouns\":{\"value\":\"\",\"scope\":\"v2-federated\"}}');
INSERT INTO `oc_accounts` VALUES ('alice','{\"displayname\":{\"value\":\"Alice\",\"scope\":\"v2-federated\",\"verified\":\"0\"},\"address\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"website\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"email\":{\"value\":\"alice@example.org\",\"scope\":\"v2-federated\",\"verified\":\"1\"},\"avatar\":{\"value\":\"\",\"scope\":\"v2-federated\",\"verified\":\"0\"},\"phone\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"twitter\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"bluesky\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"fediverse\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"organisation\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"role\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"headline\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"biography\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"birthdate\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"profile_enabled\":{\"value\":\"1\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"pronouns\":{\"value\":\"\",\"scope\":\"v2-federated\",\"verified\":\"0\"}}');
INSERT INTO `oc_accounts` VALUES ('bob','{\"displayname\":{\"value\":\"Bob\",\"scope\":\"v2-federated\",\"verified\":\"0\"},\"address\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"website\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"email\":{\"value\":\"bob@example.org\",\"scope\":\"v2-federated\",\"verified\":\"1\"},\"avatar\":{\"value\":\"\",\"scope\":\"v2-federated\",\"verified\":\"0\"},\"phone\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"twitter\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"bluesky\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"fediverse\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"organisation\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"role\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"headline\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"biography\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"birthdate\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"profile_enabled\":{\"value\":\"1\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"pronouns\":{\"value\":\"\",\"scope\":\"v2-federated\",\"verified\":\"0\"}}');
INSERT INTO `oc_accounts` VALUES ('carol','{\"displayname\":{\"value\":\"Carol\",\"scope\":\"v2-federated\",\"verified\":\"0\"},\"address\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"website\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"email\":{\"value\":\"carol@example.org\",\"scope\":\"v2-federated\",\"verified\":\"1\"},\"avatar\":{\"value\":\"\",\"scope\":\"v2-federated\",\"verified\":\"0\"},\"phone\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"twitter\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"bluesky\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"fediverse\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"organisation\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"role\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"headline\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"biography\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"birthdate\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"profile_enabled\":{\"value\":\"1\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"pronouns\":{\"value\":\"\",\"scope\":\"v2-federated\",\"verified\":\"0\"}}');
INSERT INTO `oc_accounts` VALUES ('dave','{\"displayname\":{\"value\":\"Dave\",\"scope\":\"v2-federated\",\"verified\":\"0\"},\"address\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"website\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"email\":{\"value\":\"dave@example.org\",\"scope\":\"v2-federated\",\"verified\":\"1\"},\"avatar\":{\"value\":\"\",\"scope\":\"v2-federated\",\"verified\":\"0\"},\"phone\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"twitter\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"bluesky\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"fediverse\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"organisation\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"role\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"headline\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"biography\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"birthdate\":{\"value\":\"\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"profile_enabled\":{\"value\":\"1\",\"scope\":\"v2-local\",\"verified\":\"0\"},\"pronouns\":{\"value\":\"\",\"scope\":\"v2-federated\",\"verified\":\"0\"}}');
/*!40000 ALTER TABLE `oc_accounts` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `oc_groups`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `oc_groups` (
  `gid` varchar(64) NOT NULL DEFAULT '',
  `displayname` varchar(255) NOT NULL DEFAULT 'name',
  PRIMARY KEY (`gid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `oc_groups` WRITE;
/*!40000 ALTER TABLE `oc_groups` DISABLE KEYS */;
INSERT INTO `oc_groups` VALUES ('admin','admin');
INSERT INTO `oc_groups` VALUES ('staff','staff');
INSERT INTO `oc_groups` VALUES ('team','team');
/*!40000 ALTER TABLE `oc_groups` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `oc_group_user`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `oc_group_user` (
  `gid` varchar(64) NOT NULL DEFAULT '',
  `uid` varchar(64) NOT NULL DEFAULT '',
  PRIMARY KEY (`gid`,`uid`),
  KEY `gu_uid_index` (`uid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `oc_group_user` WRITE;
/*!40000 ALTER TABLE `oc_group_user` DISABLE KEYS */;
INSERT INTO `oc_group_user` VALUES ('admin','admin');
INSERT INTO `oc_group_user` VALUES ('staff','alice');
INSERT INTO `oc_group_user` VALUES ('staff','bob');
INSERT INTO `oc_group_user` VALUES ('team','carol');
INSERT INTO `oc_group_user` VALUES ('team','dave');
/*!40000 ALTER TABLE `oc_group_user` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `oc_preferences`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `oc_preferences` (
  `userid` varchar(64) NOT NULL DEFAULT '',
  `appid` varchar(32) NOT NULL DEFAULT '',
  `configkey` varchar(64) NOT NULL DEFAULT '',
  `configvalue` longtext DEFAULT NULL,
  `lazy` smallint(5) unsigned NOT NULL DEFAULT 0,
  `type` smallint(5) unsigned NOT NULL DEFAULT 0,
  `flags` int(10) unsigned NOT NULL DEFAULT 0,
  `indexed` varchar(64) DEFAULT '',
  PRIMARY KEY (`userid`,`appid`,`configkey`),
  KEY `prefs_uid_lazy_i` (`userid`,`lazy`),
  KEY `prefs_app_key_ind_fl_i` (`appid`,`configkey`,`indexed`,`flags`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `oc_preferences` WRITE;
/*!40000 ALTER TABLE `oc_preferences` DISABLE KEYS */;
INSERT INTO `oc_preferences` VALUES ('admin','activity','configured','yes',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('admin','circles','userSingleId','j8FHLwfMWZ7fkohVKPiKpz4kOit49EH',0,1,2,'j8FHLwfMWZ7fkohVKPiKpz4kOit49EH');
INSERT INTO `oc_preferences` VALUES ('admin','core','templateDirectory','Templates/',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('admin','files_sharing','user_needs_share_refresh','0',0,4,0,'');
INSERT INTO `oc_preferences` VALUES ('admin','firstrunwizard','apphint','19',0,2,0,'');
INSERT INTO `oc_preferences` VALUES ('admin','login','firstLogin','1796914537',0,2,0,'');
INSERT INTO `oc_preferences` VALUES ('admin','login','lastLogin','1796914537',0,2,0,'');
INSERT INTO `oc_preferences` VALUES ('admin','password_policy','failedLoginAttempts','0',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('alice','activity','configured','yes',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('alice','avatar','generated','true',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('alice','avatar','version','1',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('alice','circles','userSingleId','b1iH8mRK8uL9vo1e1nVymq42CRJmDTu',0,1,2,'b1iH8mRK8uL9vo1e1nVymq42CRJmDTu');
INSERT INTO `oc_preferences` VALUES ('alice','core','templateDirectory','Templates/',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('alice','files_sharing','user_needs_share_refresh','0',0,4,0,'');
INSERT INTO `oc_preferences` VALUES ('alice','login','firstLogin','1796914546',0,2,0,'');
INSERT INTO `oc_preferences` VALUES ('alice','login','lastLogin','1796914546',0,2,0,'');
INSERT INTO `oc_preferences` VALUES ('alice','password_policy','failedLoginAttempts','0',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('alice','settings','email','alice@example.org',0,1,2,'alice@example.org');
INSERT INTO `oc_preferences` VALUES ('bob','activity','configured','yes',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('bob','avatar','generated','true',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('bob','avatar','version','1',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('bob','circles','userSingleId','4xi1AcXiwCKS76YfQufxewrHv4PXRAS',0,1,2,'4xi1AcXiwCKS76YfQufxewrHv4PXRAS');
INSERT INTO `oc_preferences` VALUES ('bob','core','templateDirectory','Templates/',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('bob','files_sharing','user_needs_share_refresh','0',0,4,0,'');
INSERT INTO `oc_preferences` VALUES ('bob','login','firstLogin','1796914547',0,2,0,'');
INSERT INTO `oc_preferences` VALUES ('bob','login','lastLogin','1796914547',0,2,0,'');
INSERT INTO `oc_preferences` VALUES ('bob','password_policy','failedLoginAttempts','0',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('bob','settings','email','bob@example.org',0,1,2,'bob@example.org');
INSERT INTO `oc_preferences` VALUES ('carol','activity','configured','yes',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('carol','avatar','generated','true',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('carol','avatar','version','1',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('carol','circles','userSingleId','nv2JD3AibKxX6N68tKmXiJCCz6Rpusf',0,1,2,'nv2JD3AibKxX6N68tKmXiJCCz6Rpusf');
INSERT INTO `oc_preferences` VALUES ('carol','core','templateDirectory','Templates/',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('carol','files_sharing','user_needs_share_refresh','0',0,4,0,'');
INSERT INTO `oc_preferences` VALUES ('carol','login','firstLogin','1796914551',0,2,0,'');
INSERT INTO `oc_preferences` VALUES ('carol','login','lastLogin','1796914551',0,2,0,'');
INSERT INTO `oc_preferences` VALUES ('carol','password_policy','failedLoginAttempts','0',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('carol','settings','email','carol@example.org',0,1,2,'carol@example.org');
INSERT INTO `oc_preferences` VALUES ('dave','avatar','generated','true',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('dave','avatar','version','1',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('dave','circles','userSingleId','3om62vtg6F6Y26fVAQJVe2CD9fZnb26',0,1,2,'3om62vtg6F6Y26fVAQJVe2CD9fZnb26');
INSERT INTO `oc_preferences` VALUES ('dave','core','enabled','false',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('dave','settings','email','dave@example.org',0,1,2,'dave@example.org');
/*!40000 ALTER TABLE `oc_preferences` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `oc_calendars`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `oc_calendars` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `principaluri` varchar(255) DEFAULT NULL,
  `displayname` varchar(255) DEFAULT NULL,
  `uri` varchar(255) DEFAULT NULL,
  `synctoken` int(10) unsigned NOT NULL DEFAULT 1,
  `description` varchar(255) DEFAULT NULL,
  `calendarorder` int(10) unsigned NOT NULL DEFAULT 0,
  `calendarcolor` varchar(255) DEFAULT NULL,
  `timezone` longtext DEFAULT NULL,
  `components` varchar(64) DEFAULT NULL,
  `transparent` smallint(6) NOT NULL DEFAULT 0,
  `deleted_at` int(10) unsigned DEFAULT NULL,
  `default_alarm_pday` int(11) DEFAULT NULL,
  `default_alarm_fday` int(11) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `calendars_index` (`principaluri`,`uri`),
  KEY `cals_princ_del_idx` (`principaluri`,`deleted_at`)
) ENGINE=InnoDB AUTO_INCREMENT=14 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `oc_calendars` WRITE;
/*!40000 ALTER TABLE `oc_calendars` DISABLE KEYS */;
INSERT INTO `oc_calendars` VALUES (1,'principals/users/admin','Personal','personal',2,NULL,0,'#00679e',NULL,'VEVENT',0,NULL,NULL,NULL);
INSERT INTO `oc_calendars` VALUES (2,'principals/users/admin','Contact birthdays','contact_birthdays',3,NULL,0,'#E9D859',NULL,'VEVENT',0,NULL,NULL,NULL);
INSERT INTO `oc_calendars` VALUES (3,'principals/system/system','Contact birthdays','contact_birthdays',1,NULL,0,'#E9D859',NULL,'VEVENT',0,NULL,NULL,NULL);
INSERT INTO `oc_calendars` VALUES (4,'principals/users/alice','Personal','personal',8,NULL,0,'#00679e',NULL,'VEVENT',0,NULL,NULL,NULL);
INSERT INTO `oc_calendars` VALUES (5,'principals/users/alice','Tasks','tasks',2,NULL,0,'#795aa4',NULL,'VTODO',0,NULL,NULL,NULL);
INSERT INTO `oc_calendars` VALUES (6,'principals/users/alice','Work','work',4,NULL,0,'#1d2d44',NULL,'VEVENT',0,NULL,NULL,NULL);
INSERT INTO `oc_calendars` VALUES (7,'principals/users/alice','Archiv 2024 (ä)','archive',3,NULL,0,'#6a994e',NULL,'VEVENT',0,NULL,NULL,NULL);
INSERT INTO `oc_calendars` VALUES (8,'principals/users/bob','Personal','personal',2,NULL,0,'#00679e',NULL,'VEVENT',0,NULL,NULL,NULL);
INSERT INTO `oc_calendars` VALUES (9,'principals/users/bob','Projects','projects',3,NULL,0,'#c1121f',NULL,'VEVENT',0,NULL,NULL,NULL);
INSERT INTO `oc_calendars` VALUES (10,'principals/users/alice','Scratch','scratch',2,NULL,0,'#999999',NULL,'VEVENT',0,1796914550,NULL,NULL);
INSERT INTO `oc_calendars` VALUES (11,'principals/users/carol','Personal','personal',2,NULL,0,'#00679e',NULL,'VEVENT',0,NULL,NULL,NULL);
INSERT INTO `oc_calendars` VALUES (12,'principals/users/alice','Contact birthdays','contact_birthdays',5,NULL,0,'#E9D859',NULL,'VEVENT',0,NULL,NULL,NULL);
INSERT INTO `oc_calendars` VALUES (13,'principals/users/bob','Contact birthdays','contact_birthdays',1,NULL,0,'#E9D859',NULL,'VEVENT',0,NULL,NULL,NULL);
/*!40000 ALTER TABLE `oc_calendars` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `oc_calendarobjects`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `oc_calendarobjects` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `calendardata` longblob DEFAULT NULL,
  `uri` varchar(255) DEFAULT NULL,
  `calendarid` bigint(20) unsigned NOT NULL,
  `lastmodified` int(10) unsigned DEFAULT NULL,
  `etag` varchar(32) DEFAULT NULL,
  `size` bigint(20) unsigned NOT NULL,
  `componenttype` varchar(8) DEFAULT NULL,
  `firstoccurence` bigint(20) unsigned DEFAULT NULL,
  `lastoccurence` bigint(20) unsigned DEFAULT NULL,
  `uid` varchar(512) DEFAULT NULL,
  `classification` int(11) DEFAULT 0,
  `calendartype` int(11) NOT NULL DEFAULT 0,
  `deleted_at` int(10) unsigned DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `calobjects_index` (`calendarid`,`calendartype`,`uri`),
  UNIQUE KEY `calobjects_by_uid_index` (`calendarid`,`calendartype`,`uid`),
  KEY `calobj_clssfction_index` (`classification`)
) ENGINE=InnoDB AUTO_INCREMENT=24 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `oc_calendarobjects` WRITE;
/*!40000 ALTER TABLE `oc_calendarobjects` DISABLE KEYS */;
INSERT INTO `oc_calendarobjects` VALUES (1,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//Sabre//Sabre VObject 4.5.6//EN\r\nCALSCALE:GREGORIAN\r\nBEGIN:VEVENT\r\nUID:9REDbiCuSTEYLW3J8ga1VYjCWSwNxdKK\r\nDTSTAMP:20261210T145537Z\r\nSUMMARY:Example event - open me!\r\nDTSTART:20261217T100000Z\r\nDTEND:20261217T110000Z\r\nDESCRIPTION:Welcome to Nextcloud Calendar!\\n\\nThis is a sample event - expl\r\n ore the flexibility of planning with Nextcloud Calendar by making any edit\r\n s you want!\\n\\nWith Nextcloud Calendar\\, you can:\\n- Create\\, edit\\, and m\r\n anage events effortlessly.\\n- Create multiple calendars and share them wit\r\n h teammates\\, friends\\, or family.\\n- Check availability and display your \r\n busy times to others.\\n- Seamlessly integrate with apps and devices via Ca\r\n lDAV.\\n- Customize your experience: schedule recurring events\\, adjust not\r\n ifications and other settings.\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','9REDbiCuSTEYLW3J8ga1VYjCWSwNxdKK.ics',1,1796914537,'0ffc8642358d287bbfbafacdc7c87d5b',853,'VEVENT',1797501600,1797505200,'9REDbiCuSTEYLW3J8ga1VYjCWSwNxdKK',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (3,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//Sabre//Sabre VObject 4.5.6//EN\r\nCALSCALE:GREGORIAN\r\nBEGIN:VEVENT\r\nUID:uOh8H2JMe58smKC2sONM261rOouJv4p0\r\nDTSTAMP:20261210T145546Z\r\nSUMMARY:Example event - open me!\r\nDTSTART:20261217T100000Z\r\nDTEND:20261217T110000Z\r\nDESCRIPTION:Welcome to Nextcloud Calendar!\\n\\nThis is a sample event - expl\r\n ore the flexibility of planning with Nextcloud Calendar by making any edit\r\n s you want!\\n\\nWith Nextcloud Calendar\\, you can:\\n- Create\\, edit\\, and m\r\n anage events effortlessly.\\n- Create multiple calendars and share them wit\r\n h teammates\\, friends\\, or family.\\n- Check availability and display your \r\n busy times to others.\\n- Seamlessly integrate with apps and devices via Ca\r\n lDAV.\\n- Customize your experience: schedule recurring events\\, adjust not\r\n ifications and other settings.\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','uOh8H2JMe58smKC2sONM261rOouJv4p0.ics',4,1796914546,'b4a26421f7909e31ab99e772799a79d9',853,'VEVENT',1797501600,1797505200,'uOh8H2JMe58smKC2sONM261rOouJv4p0',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (4,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//Sabre//Sabre VObject 4.5.6//EN\r\nCALSCALE:GREGORIAN\r\nBEGIN:VEVENT\r\nUID:1lRt7jDYw5mZZayM25829F8Sqh9UdNRD\r\nDTSTAMP:20261210T145547Z\r\nSUMMARY:Example event - open me!\r\nDTSTART:20261217T100000Z\r\nDTEND:20261217T110000Z\r\nDESCRIPTION:Welcome to Nextcloud Calendar!\\n\\nThis is a sample event - expl\r\n ore the flexibility of planning with Nextcloud Calendar by making any edit\r\n s you want!\\n\\nWith Nextcloud Calendar\\, you can:\\n- Create\\, edit\\, and m\r\n anage events effortlessly.\\n- Create multiple calendars and share them wit\r\n h teammates\\, friends\\, or family.\\n- Check availability and display your \r\n busy times to others.\\n- Seamlessly integrate with apps and devices via Ca\r\n lDAV.\\n- Customize your experience: schedule recurring events\\, adjust not\r\n ifications and other settings.\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','1lRt7jDYw5mZZayM25829F8Sqh9UdNRD.ics',8,1796914547,'40f5a00edd35d4c66ed1d55fc813b5a6',853,'VEVENT',1797501600,1797505200,'1lRt7jDYw5mZZayM25829F8Sqh9UdNRD',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (5,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//nextcloud fixture//EN\r\nBEGIN:VEVENT\r\nUID:standup\r\nDTSTAMP:20260101T000000Z\r\nSUMMARY:Standup\r\nDTSTART:20260302T080000Z\r\nDTEND:20260302T083000Z\r\nRRULE:FREQ=WEEKLY;COUNT=6\r\nEXDATE:20260309T080000Z\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','standup.ics',4,1796914548,'51b4333b3e8836da14da904588d8b086',262,'VEVENT',1772438400,1775464200,'standup',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (6,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//nextcloud fixture//EN\r\nBEGIN:VEVENT\r\nUID:holiday\r\nDTSTAMP:20260101T000000Z\r\nSUMMARY:Summer holiday\r\nDTSTART;VALUE=DATE:20260801\r\nDTEND;VALUE=DATE:20260815\r\nTRANSP:TRANSPARENT\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','holiday.ics',4,1796914548,'4689a5b7309028e7a8cc480a47b3fbd5',243,'VEVENT',1785542400,1786752000,'holiday',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (7,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//nextcloud fixture//EN\r\nBEGIN:VEVENT\r\nUID:dentist\r\nDTSTAMP:20260101T000000Z\r\nSUMMARY:Dentist\r\nDTSTART:20260210T090000Z\r\nDTEND:20260210T094500Z\r\nCLASS:PRIVATE\r\nSTATUS:TENTATIVE\r\nLOCATION:Main street 4\\, Prague\r\nORGANIZER:mailto:alice@example.org\r\nATTENDEE;CN=Outside;PARTSTAT=ACCEPTED;SCHEDULE-STATUS=3.7:mailto:outside@ex\r\n ample.net\r\nBEGIN:VALARM\r\nACTION:DISPLAY\r\nDESCRIPTION:reminder\r\nTRIGGER:-PT15M\r\nEND:VALARM\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','dentist.ics',4,1796914549,'bf89e34eb730f8645d32ddd1d220a212',481,'VEVENT',1770714000,1770716700,'dentist',1,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (8,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//nextcloud fixture//EN\r\nBEGIN:VEVENT\r\nUID:besprechung\r\nDTSTAMP:20260101T000000Z\r\nSUMMARY:Besprechung Café ü\r\nDTSTART:20260415T100000Z\r\nDTEND:20260415T110000Z\r\nDESCRIPTION:Line one\\nLine two\\, with a comma\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','besprechung.ics',4,1796914549,'f6923a43b512650ecfa9f410fb75f7e0',274,'VEVENT',1776247200,1776250800,'besprechung',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (9,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//nextcloud fixture//EN\r\nBEGIN:VTODO\r\nUID:buy-milk\r\nDTSTAMP:20260101T000000Z\r\nSUMMARY:Buy milk\r\nDUE:20260320T120000Z\r\nSTATUS:NEEDS-ACTION\r\nPRIORITY:5\r\nEND:VTODO\r\nEND:VCALENDAR\r\n','buy-milk.ics',5,1796914549,'472e8170e76289b215d15b58aa0c314b',215,'VTODO',0,0,'buy-milk',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (10,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//nextcloud fixture//EN\r\nBEGIN:VEVENT\r\nUID:planning-1\r\nDTSTAMP:20260101T000000Z\r\nSUMMARY:Planning 1\r\nDTSTART:20260501T130000Z\r\nDTEND:20260501T140000Z\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','planning-1.ics',6,1796914549,'c733110befd615f36290135183ff6369',216,'VEVENT',1777640400,1777644000,'planning-1',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (11,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//nextcloud fixture//EN\r\nBEGIN:VEVENT\r\nUID:planning-2\r\nDTSTAMP:20260101T000000Z\r\nSUMMARY:Planning 2\r\nDTSTART:20260502T130000Z\r\nDTEND:20260502T140000Z\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','planning-2.ics',6,1796914549,'f4e873144a56dcbddf38beba380e5c1f',216,'VEVENT',1777726800,1777730400,'planning-2',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (12,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//nextcloud fixture//EN\r\nBEGIN:VEVENT\r\nUID:planning-3\r\nDTSTAMP:20260101T000000Z\r\nSUMMARY:Planning 3\r\nDTSTART:20260503T130000Z\r\nDTEND:20260503T140000Z\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','planning-3.ics',6,1796914549,'d042df491932fcaa01d8e7dd04a3c0f1',216,'VEVENT',1777813200,1777816800,'planning-3',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (13,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//nextcloud fixture//EN\r\nBEGIN:VEVENT\r\nUID:old-1\r\nDTSTAMP:20260101T000000Z\r\nSUMMARY:Alter Termin 1\r\nDTSTART:20240301T100000Z\r\nDTEND:20240301T110000Z\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','old-1.ics',7,1796914549,'5676fe9377b4a3d4620d945243ee9dfa',215,'VEVENT',1709287200,1709290800,'old-1',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (14,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//nextcloud fixture//EN\r\nBEGIN:VEVENT\r\nUID:old-2\r\nDTSTAMP:20260101T000000Z\r\nSUMMARY:Alter Termin 2\r\nDTSTART:20240302T100000Z\r\nDTEND:20240302T110000Z\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','old-2.ics',7,1796914549,'2d0648e4413aba7b44964550b0a3a340',215,'VEVENT',1709373600,1709377200,'old-2',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (15,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//nextcloud fixture//EN\r\nBEGIN:VEVENT\r\nUID:kickoff-1\r\nDTSTAMP:20260101T000000Z\r\nSUMMARY:Project step 1\r\nDTSTART:20260601T100000Z\r\nDTEND:20260601T110000Z\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','kickoff-1.ics',9,1796914549,'1572640afc12b3e282cb37a3c83493f6',219,'VEVENT',1780308000,1780311600,'kickoff-1',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (16,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//nextcloud fixture//EN\r\nBEGIN:VEVENT\r\nUID:kickoff-2\r\nDTSTAMP:20260101T000000Z\r\nSUMMARY:Project step 2\r\nDTSTART:20260602T100000Z\r\nDTEND:20260602T110000Z\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','kickoff-2.ics',9,1796914550,'0bcbdd5a2eff252123a8872936949902',219,'VEVENT',1780394400,1780398000,'kickoff-2',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (17,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//nextcloud fixture//EN\r\nBEGIN:VEVENT\r\nUID:cancelled\r\nDTSTAMP:20260101T000000Z\r\nSUMMARY:Cancelled trip\r\nDTSTART:20260601T080000Z\r\nDTEND:20260601T180000Z\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','cancelled-deleted.ics',4,1796914550,'664d2cf50f9966cfb82c63e06aac73a7',219,'VEVENT',1780300800,1780336800,'cancelled',0,0,1796914550);
INSERT INTO `oc_calendarobjects` VALUES (18,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//nextcloud fixture//EN\r\nBEGIN:VEVENT\r\nUID:scratch-1\r\nDTSTAMP:20260101T000000Z\r\nSUMMARY:Scratch event\r\nDTSTART:20260701T080000Z\r\nDTEND:20260701T090000Z\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','scratch-1.ics',10,1796914550,'4afde23642fa2a21aea6aa89e258b5bb',218,'VEVENT',1782892800,1782896400,'scratch-1',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (19,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//Sabre//Sabre VObject 4.5.6//EN\r\nCALSCALE:GREGORIAN\r\nBEGIN:VEVENT\r\nUID:IZoKkkISLyWQC6tDAbeSo275ow7i9T8r\r\nDTSTAMP:20261210T145551Z\r\nSUMMARY:Example event - open me!\r\nDTSTART:20261217T100000Z\r\nDTEND:20261217T110000Z\r\nDESCRIPTION:Welcome to Nextcloud Calendar!\\n\\nThis is a sample event - expl\r\n ore the flexibility of planning with Nextcloud Calendar by making any edit\r\n s you want!\\n\\nWith Nextcloud Calendar\\, you can:\\n- Create\\, edit\\, and m\r\n anage events effortlessly.\\n- Create multiple calendars and share them wit\r\n h teammates\\, friends\\, or family.\\n- Check availability and display your \r\n busy times to others.\\n- Seamlessly integrate with apps and devices via Ca\r\n lDAV.\\n- Customize your experience: schedule recurring events\\, adjust not\r\n ifications and other settings.\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','IZoKkkISLyWQC6tDAbeSo275ow7i9T8r.ics',11,1796914551,'8bab6f8fe0662b019fe0f4558297188f',853,'VEVENT',1797501600,1797505200,'IZoKkkISLyWQC6tDAbeSo275ow7i9T8r',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (20,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nCALSCALE:GREGORIAN\r\nPRODID:-//IDN nextcloud.com//Birthday calendar//EN\r\nBEGIN:VEVENT\r\nDTSTAMP:20261210T145552Z\r\nDTSTART;VALUE=DATE:19850514\r\nDTEND;VALUE=DATE:19850515\r\nUID:card-alice-contacts-004\r\nRRULE:FREQ=YEARLY\r\nSUMMARY:🎂 Contact004 Example (1985)\r\nTRANSP:TRANSPARENT\r\nX-NEXTCLOUD-BC-FIELD-TYPE:BDAY\r\nX-NEXTCLOUD-BC-UNKNOWN-YEAR:0\r\nX-NEXTCLOUD-BC-YEAR:1985\r\nBEGIN:VALARM\r\nTRIGGER;VALUE=DURATION:PT9H\r\nACTION:DISPLAY\r\nDESCRIPTION:🎂 Contact004 Example (1985)\r\nEND:VALARM\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','contacts-card-004.vcf.ics',12,1796914552,'2f7c8b0d05ea5072cb51517c42040eec',537,'VEVENT',484876800,2145916800,'card-alice-contacts-004',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (21,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nCALSCALE:GREGORIAN\r\nPRODID:-//IDN nextcloud.com//Birthday calendar//EN\r\nBEGIN:VEVENT\r\nDTSTAMP:20261210T145553Z\r\nDTSTART;VALUE=DATE:19850918\r\nDTEND;VALUE=DATE:19850919\r\nUID:card-alice-contacts-008\r\nRRULE:FREQ=YEARLY\r\nSUMMARY:🎂 Contact008 Example (1985)\r\nTRANSP:TRANSPARENT\r\nX-NEXTCLOUD-BC-FIELD-TYPE:BDAY\r\nX-NEXTCLOUD-BC-UNKNOWN-YEAR:0\r\nX-NEXTCLOUD-BC-YEAR:1985\r\nBEGIN:VALARM\r\nTRIGGER;VALUE=DURATION:PT9H\r\nACTION:DISPLAY\r\nDESCRIPTION:🎂 Contact008 Example (1985)\r\nEND:VALARM\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','contacts-card-008.vcf.ics',12,1796914553,'ec626b3b9451c1706588a89d4abff6bd',537,'VEVENT',495849600,2145916800,'card-alice-contacts-008',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (22,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nCALSCALE:GREGORIAN\r\nPRODID:-//IDN nextcloud.com//Birthday calendar//EN\r\nBEGIN:VEVENT\r\nDTSTAMP:20261210T145553Z\r\nDTSTART;VALUE=DATE:19850413\r\nDTEND;VALUE=DATE:19850414\r\nUID:card-alice-contacts-012\r\nRRULE:FREQ=YEARLY\r\nSUMMARY:🎂 Contact012 Example (1985)\r\nTRANSP:TRANSPARENT\r\nX-NEXTCLOUD-BC-FIELD-TYPE:BDAY\r\nX-NEXTCLOUD-BC-UNKNOWN-YEAR:0\r\nX-NEXTCLOUD-BC-YEAR:1985\r\nBEGIN:VALARM\r\nTRIGGER;VALUE=DURATION:PT9H\r\nACTION:DISPLAY\r\nDESCRIPTION:🎂 Contact012 Example (1985)\r\nEND:VALARM\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','contacts-card-012.vcf.ics',12,1796914553,'c0c81ef324c2e2538ef90d7d0b6defb9',537,'VEVENT',482198400,2145916800,'card-alice-contacts-012',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (23,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nCALSCALE:GREGORIAN\r\nPRODID:-//IDN nextcloud.com//Birthday calendar//EN\r\nBEGIN:VEVENT\r\nDTSTAMP:20261210T145554Z\r\nDTSTART;VALUE=DATE:19850514\r\nDTEND;VALUE=DATE:19850515\r\nUID:card-alice-friends-004\r\nRRULE:FREQ=YEARLY\r\nSUMMARY:🎂 Contact004 Example (1985)\r\nTRANSP:TRANSPARENT\r\nX-NEXTCLOUD-BC-FIELD-TYPE:BDAY\r\nX-NEXTCLOUD-BC-UNKNOWN-YEAR:0\r\nX-NEXTCLOUD-BC-YEAR:1985\r\nBEGIN:VALARM\r\nTRIGGER;VALUE=DURATION:PT9H\r\nACTION:DISPLAY\r\nDESCRIPTION:🎂 Contact004 Example (1985)\r\nEND:VALARM\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','friends-card-004.vcf.ics',12,1796914554,'5e4daef6b1d97803cedbd169fe4a78b0',536,'VEVENT',484876800,2145916800,'card-alice-friends-004',0,0,NULL);
/*!40000 ALTER TABLE `oc_calendarobjects` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `oc_calendarchanges`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `oc_calendarchanges` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `uri` varchar(255) DEFAULT NULL,
  `synctoken` int(10) unsigned NOT NULL DEFAULT 1,
  `calendarid` bigint(20) NOT NULL,
  `operation` smallint(6) NOT NULL,
  `calendartype` int(11) NOT NULL DEFAULT 0,
  `created_at` int(11) NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  KEY `calid_type_synctoken` (`calendarid`,`calendartype`,`synctoken`)
) ENGINE=InnoDB AUTO_INCREMENT=26 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `oc_calendarchanges` WRITE;
/*!40000 ALTER TABLE `oc_calendarchanges` DISABLE KEYS */;
INSERT INTO `oc_calendarchanges` VALUES (1,'9REDbiCuSTEYLW3J8ga1VYjCWSwNxdKK.ics',1,1,1,0,1796914537);
INSERT INTO `oc_calendarchanges` VALUES (2,'contacts-default.ics',1,2,1,0,1796914537);
INSERT INTO `oc_calendarchanges` VALUES (3,'contacts-default.ics',2,2,3,0,1796914542);
INSERT INTO `oc_calendarchanges` VALUES (4,'uOh8H2JMe58smKC2sONM261rOouJv4p0.ics',1,4,1,0,1796914546);
INSERT INTO `oc_calendarchanges` VALUES (5,'1lRt7jDYw5mZZayM25829F8Sqh9UdNRD.ics',1,8,1,0,1796914547);
INSERT INTO `oc_calendarchanges` VALUES (6,'standup.ics',2,4,1,0,1796914548);
INSERT INTO `oc_calendarchanges` VALUES (7,'holiday.ics',3,4,1,0,1796914548);
INSERT INTO `oc_calendarchanges` VALUES (8,'dentist.ics',4,4,1,0,1796914549);
INSERT INTO `oc_calendarchanges` VALUES (9,'besprechung.ics',5,4,1,0,1796914549);
INSERT INTO `oc_calendarchanges` VALUES (10,'buy-milk.ics',1,5,1,0,1796914549);
INSERT INTO `oc_calendarchanges` VALUES (11,'planning-1.ics',1,6,1,0,1796914549);
INSERT INTO `oc_calendarchanges` VALUES (12,'planning-2.ics',2,6,1,0,1796914549);
INSERT INTO `oc_calendarchanges` VALUES (13,'planning-3.ics',3,6,1,0,1796914549);
INSERT INTO `oc_calendarchanges` VALUES (14,'old-1.ics',1,7,1,0,1796914549);
INSERT INTO `oc_calendarchanges` VALUES (15,'old-2.ics',2,7,1,0,1796914549);
INSERT INTO `oc_calendarchanges` VALUES (16,'kickoff-1.ics',1,9,1,0,1796914549);
INSERT INTO `oc_calendarchanges` VALUES (17,'kickoff-2.ics',2,9,1,0,1796914550);
INSERT INTO `oc_calendarchanges` VALUES (18,'cancelled.ics',6,4,1,0,1796914550);
INSERT INTO `oc_calendarchanges` VALUES (19,'cancelled.ics',7,4,3,0,1796914550);
INSERT INTO `oc_calendarchanges` VALUES (20,'scratch-1.ics',1,10,1,0,1796914550);
INSERT INTO `oc_calendarchanges` VALUES (21,'IZoKkkISLyWQC6tDAbeSo275ow7i9T8r.ics',1,11,1,0,1796914551);
INSERT INTO `oc_calendarchanges` VALUES (22,'contacts-card-004.vcf.ics',1,12,1,0,1796914552);
INSERT INTO `oc_calendarchanges` VALUES (23,'contacts-card-008.vcf.ics',2,12,1,0,1796914553);
INSERT INTO `oc_calendarchanges` VALUES (24,'contacts-card-012.vcf.ics',3,12,1,0,1796914553);
INSERT INTO `oc_calendarchanges` VALUES (25,'friends-card-004.vcf.ics',4,12,1,0,1796914554);
/*!40000 ALTER TABLE `oc_calendarchanges` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `oc_calendarsubscriptions`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `oc_calendarsubscriptions` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `uri` varchar(255) DEFAULT NULL,
  `principaluri` varchar(255) DEFAULT NULL,
  `displayname` varchar(100) DEFAULT NULL,
  `refreshrate` varchar(10) DEFAULT NULL,
  `calendarorder` int(10) unsigned NOT NULL DEFAULT 0,
  `calendarcolor` varchar(255) DEFAULT NULL,
  `striptodos` smallint(6) DEFAULT NULL,
  `stripalarms` smallint(6) DEFAULT NULL,
  `stripattachments` smallint(6) DEFAULT NULL,
  `lastmodified` int(10) unsigned DEFAULT NULL,
  `synctoken` int(10) unsigned NOT NULL DEFAULT 1,
  `source` longtext DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `calsub_index` (`principaluri`,`uri`)
) ENGINE=InnoDB AUTO_INCREMENT=2 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `oc_calendarsubscriptions` WRITE;
/*!40000 ALTER TABLE `oc_calendarsubscriptions` DISABLE KEYS */;
INSERT INTO `oc_calendarsubscriptions` VALUES (1,'holidays','principals/users/alice','Holidays',NULL,0,NULL,NULL,NULL,NULL,1796914552,1,'https://calendar.invalid/holidays.ics');
/*!40000 ALTER TABLE `oc_calendarsubscriptions` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `oc_calendars_federated`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `oc_calendars_federated` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `display_name` varchar(255) NOT NULL,
  `color` varchar(7) DEFAULT NULL,
  `uri` varchar(255) NOT NULL,
  `principaluri` varchar(255) NOT NULL,
  `remote_Url` varchar(255) NOT NULL,
  `token` varchar(255) NOT NULL,
  `sync_token` int(10) unsigned NOT NULL DEFAULT 0,
  `last_sync` bigint(20) unsigned DEFAULT NULL,
  `shared_by` varchar(255) NOT NULL,
  `shared_by_display_name` varchar(255) NOT NULL,
  `components` varchar(255) NOT NULL,
  `permissions` int(11) NOT NULL,
  `state` int(10) unsigned NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  KEY `fedcals_uris_index` (`principaluri`,`uri`),
  KEY `fedcals_last_sync_index` (`last_sync`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `oc_calendars_federated` WRITE;
/*!40000 ALTER TABLE `oc_calendars_federated` DISABLE KEYS */;
/*!40000 ALTER TABLE `oc_calendars_federated` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `oc_schedulingobjects`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `oc_schedulingobjects` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `principaluri` varchar(255) DEFAULT NULL,
  `calendardata` longblob DEFAULT NULL,
  `uri` varchar(255) DEFAULT NULL,
  `lastmodified` int(10) unsigned DEFAULT NULL,
  `etag` varchar(32) DEFAULT NULL,
  `size` bigint(20) unsigned NOT NULL,
  PRIMARY KEY (`id`),
  KEY `schedulobj_principuri_index` (`principaluri`),
  KEY `schedulobj_lastmodified_idx` (`lastmodified`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `oc_schedulingobjects` WRITE;
/*!40000 ALTER TABLE `oc_schedulingobjects` DISABLE KEYS */;
/*!40000 ALTER TABLE `oc_schedulingobjects` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `oc_dav_shares`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `oc_dav_shares` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `principaluri` varchar(255) DEFAULT NULL,
  `type` varchar(255) DEFAULT NULL,
  `access` smallint(6) DEFAULT NULL,
  `resourceid` bigint(20) unsigned NOT NULL,
  `publicuri` varchar(255) DEFAULT NULL,
  `token` varchar(255) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `dav_shares_index` (`principaluri`,`resourceid`,`type`,`publicuri`),
  KEY `dav_shares_resourceid_type` (`resourceid`,`type`),
  KEY `dav_shares_resourceid_access` (`resourceid`,`access`)
) ENGINE=InnoDB AUTO_INCREMENT=7 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `oc_dav_shares` WRITE;
/*!40000 ALTER TABLE `oc_dav_shares` DISABLE KEYS */;
INSERT INTO `oc_dav_shares` VALUES (1,'principals/users/bob','calendar',2,6,NULL,NULL);
INSERT INTO `oc_dav_shares` VALUES (2,'principals/groups/team','calendar',3,6,NULL,NULL);
INSERT INTO `oc_dav_shares` VALUES (3,'principals/users/alice','calendar',2,9,NULL,NULL);
INSERT INTO `oc_dav_shares` VALUES (4,'principals/users/carol','calendar',5,6,NULL,NULL);
INSERT INTO `oc_dav_shares` VALUES (5,'principals/users/alice','calendar',4,7,'wF7gC7RCH28jFkf4',NULL);
INSERT INTO `oc_dav_shares` VALUES (6,'principals/users/bob','addressbook',2,6,NULL,NULL);
/*!40000 ALTER TABLE `oc_dav_shares` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `oc_dav_cal_proxy`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `oc_dav_cal_proxy` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `owner_id` varchar(64) NOT NULL,
  `proxy_id` varchar(64) NOT NULL,
  `permissions` int(10) unsigned DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `dav_cal_proxy_uidx` (`owner_id`,`proxy_id`,`permissions`),
  KEY `dav_cal_proxy_ipid` (`proxy_id`)
) ENGINE=InnoDB AUTO_INCREMENT=2 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `oc_dav_cal_proxy` WRITE;
/*!40000 ALTER TABLE `oc_dav_cal_proxy` DISABLE KEYS */;
INSERT INTO `oc_dav_cal_proxy` VALUES (1,'principals/users/alice','principals/users/bob',3);
/*!40000 ALTER TABLE `oc_dav_cal_proxy` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `oc_dav_absence`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `oc_dav_absence` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `user_id` varchar(64) NOT NULL,
  `first_day` varchar(10) NOT NULL,
  `last_day` varchar(10) NOT NULL,
  `status` varchar(100) NOT NULL,
  `message` longtext NOT NULL,
  `replacement_user_id` varchar(64) DEFAULT '',
  `replacement_user_display_name` varchar(64) DEFAULT '',
  PRIMARY KEY (`id`),
  UNIQUE KEY `dav_absence_uid_idx` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `oc_dav_absence` WRITE;
/*!40000 ALTER TABLE `oc_dav_absence` DISABLE KEYS */;
/*!40000 ALTER TABLE `oc_dav_absence` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `oc_properties`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `oc_properties` (
  `id` bigint(20) NOT NULL AUTO_INCREMENT,
  `userid` varchar(64) NOT NULL DEFAULT '',
  `propertypath` varchar(255) NOT NULL DEFAULT '',
  `propertyname` varchar(255) NOT NULL DEFAULT '',
  `propertyvalue` longtext NOT NULL,
  `valuetype` smallint(6) DEFAULT 1,
  PRIMARY KEY (`id`),
  KEY `properties_path_index` (`userid`,`propertypath`),
  KEY `properties_pathonly_index` (`propertypath`),
  KEY `properties_name_path_user` (`propertyname`,`propertypath`,`userid`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `oc_properties` WRITE;
/*!40000 ALTER TABLE `oc_properties` DISABLE KEYS */;
/*!40000 ALTER TABLE `oc_properties` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `oc_addressbooks`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `oc_addressbooks` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `principaluri` varchar(255) DEFAULT NULL,
  `displayname` varchar(255) DEFAULT NULL,
  `uri` varchar(255) DEFAULT NULL,
  `description` varchar(255) DEFAULT NULL,
  `synctoken` int(10) unsigned NOT NULL DEFAULT 1,
  PRIMARY KEY (`id`),
  UNIQUE KEY `addressbook_index` (`principaluri`,`uri`)
) ENGINE=InnoDB AUTO_INCREMENT=7 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `oc_addressbooks` WRITE;
/*!40000 ALTER TABLE `oc_addressbooks` DISABLE KEYS */;
INSERT INTO `oc_addressbooks` VALUES (1,'principals/system/system','system','system','System addressbook which holds all users of this instance',14);
INSERT INTO `oc_addressbooks` VALUES (2,'principals/users/admin','Contacts','contacts',NULL,3);
INSERT INTO `oc_addressbooks` VALUES (3,'principals/users/alice','Contacts','contacts',NULL,13);
INSERT INTO `oc_addressbooks` VALUES (4,'principals/users/bob','Contacts','contacts',NULL,4);
INSERT INTO `oc_addressbooks` VALUES (5,'principals/users/carol','Contacts','contacts',NULL,1);
INSERT INTO `oc_addressbooks` VALUES (6,'principals/users/alice','Friends','friends',NULL,6);
/*!40000 ALTER TABLE `oc_addressbooks` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `oc_cards`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `oc_cards` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `addressbookid` bigint(20) NOT NULL DEFAULT 0,
  `carddata` longblob DEFAULT NULL,
  `uri` varchar(255) DEFAULT NULL,
  `lastmodified` bigint(20) unsigned DEFAULT NULL,
  `etag` varchar(32) DEFAULT NULL,
  `size` bigint(20) unsigned NOT NULL,
  `uid` varchar(255) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `cards_abiduri` (`addressbookid`,`uri`)
) ENGINE=InnoDB AUTO_INCREMENT=26 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `oc_cards` WRITE;
/*!40000 ALTER TABLE `oc_cards` DISABLE KEYS */;
INSERT INTO `oc_cards` VALUES (2,1,'BEGIN:VCARD\r\nVERSION:3.0\r\nPRODID:-//Sabre//Sabre VObject 4.5.6//EN\r\nUID:alice\r\nFN;X-NC-SCOPE=v2-federated:Alice\r\nN;X-NC-SCOPE=v2-federated:Alice;;;;\r\nEMAIL;TYPE=OTHER;X-NC-SCOPE=v2-federated:alice@example.org\r\nPHOTO;ENCODING=b;TYPE=image/png;0=v2-federated:iVBORw0KGgoAAAANSUhEUgAAAgAA\r\n AAIACAYAAAD0eNT6AAAACXBIWXMAAA7EAAAOxAGVKw4bAAAeWUlEQVR4nO3d13Jc19mg4Q+JBM\r\n GcMyVRDGICZStYtqtmTufkP59Lm4uYS5iqqTmQGZSIwCyJFIlIAiBAgMjdPQeyflv6CQkke60O\r\n 63mObNnV3y6xCLy9915rdczNLNYCAChKZ6MvAADITwAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAA\r\n AUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAU\r\n SAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSA\r\n AAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAA\r\n QIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQI\r\n EEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEE\r\n AAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAA\r\n AUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAU\r\n SAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSA\r\n AAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAA\r\n QIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQI\r\n EEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEE\r\n AAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUqLvRFwDUx+z0Yvzv//V1ss\r\n //7/9xPs72H072+UBeAgDaxOC1pzE1Pp/s87/5f48FALQRjwCgDdRqEUPXR5LOeHx/KuZmlpLO\r\n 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\r\n M+qYm1l0eDUAFMYdAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgA\r\n IJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJ\r\n AAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAA\r\n AokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAo\r\n kAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokA\r\n AAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAA\r\n gAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgA\r\n IJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJ\r\n AAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAA\r\n AokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAo\r\n kAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokA\r\n AAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAA\r\n gAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAo0P8HFE6tH6Gt6sIAAAAASUVORK5CYI\r\n I=\r\nX-SOCIALPROFILE;TYPE=NEXTCLOUD;X-NC-SCOPE=v2-published:http://localhost:180\r\n 90/u/alice\r\nCLOUD:alice@http://localhost:18090\r\nEND:VCARD\r\n','Database:alice.vcf',1796914543,'dc9a0e9ec3f85132431de3d519b7309f',11286,'alice');
INSERT INTO `oc_cards` VALUES (3,1,'BEGIN:VCARD\r\nVERSION:3.0\r\nPRODID:-//Sabre//Sabre VObject 4.5.6//EN\r\nUID:bob\r\nFN;X-NC-SCOPE=v2-federated:Bob\r\nN;X-NC-SCOPE=v2-federated:Bob;;;;\r\nEMAIL;TYPE=OTHER;X-NC-SCOPE=v2-federated:bob@example.org\r\nPHOTO;ENCODING=b;TYPE=image/png;0=v2-federated:iVBORw0KGgoAAAANSUhEUgAAAgAA\r\n AAIACAYAAAD0eNT6AAAACXBIWXMAAA7EAAAOxAGVKw4bAAAbJ0lEQVR4nO3d+Y/c933f8ffM7H\r\n 2fPHZ5UxRFyaRkWbJsyanl201txa6RpgfQogWK/tZ/p0BRoGnRoEjjtHBsxI7jJJalxLJkSbZO\r\n iiLF+1juknufc/UHtQIc2Iotaz7fmf08HgAhiRbwegug6Kdmd75TWttcbgYAkJVy0QcAAOkJAA\r\n DIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADI\r\n kAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkA\r\n AAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAA\r\n gAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgA\r\n wJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJ\r\n AADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAA\r\n DIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADI\r\n kAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkA\r\n AAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAA\r\n gAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgA\r\n wJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJ\r\n AADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAA\r\n DIkAAAgAwJAADIUFfRB0ARVjYW4+lXv130GcmUSuUolSJKUY5SqRTlUjkqla4olypRqXRFpVyJ\r\n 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\r\n itHByeiqdBd9GhACAPgVyqVyVMpdUS5XolLpikqpEpVKJSrlrqiUK9Hb3R/9PYPR3zsUAz2D0d\r\n 87+P/+ejAGeoc8ihfaXGltc7lZ9BEAQFrlog8AANITAACQIQEAABkSAACQIQEAABkSAACQIQEA\r\n ABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAAB\r\n kSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkS\r\n AACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAA\r\n CQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQ\r\n IQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQ\r\n EAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEA\r\n ABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAAB\r\n kSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkS\r\n AACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAA\r\n CQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQ\r\n IQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQ\r\n EAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABn6v/ofu+cx\r\n jP3RAAAAAElFTkSuQmCC\r\nX-SOCIALPROFILE;TYPE=NEXTCLOUD;X-NC-SCOPE=v2-published:http://localhost:180\r\n 90/u/bob\r\nCLOUD:bob@http://localhost:18090\r\nEND:VCARD\r\n','Database:bob.vcf',1796914544,'dfc2725c35337d92180fa2a21ec373e9',10137,'bob');
INSERT INTO `oc_cards` VALUES (4,1,'BEGIN:VCARD\r\nVERSION:3.0\r\nPRODID:-//Sabre//Sabre VObject 4.5.6//EN\r\nUID:carol\r\nFN;X-NC-SCOPE=v2-federated:Carol\r\nN;X-NC-SCOPE=v2-federated:Carol;;;;\r\nEMAIL;TYPE=OTHER;X-NC-SCOPE=v2-federated:carol@example.org\r\nPHOTO;ENCODING=b;TYPE=image/png;0=v2-federated:iVBORw0KGgoAAAANSUhEUgAAAgAA\r\n AAIACAYAAAD0eNT6AAAACXBIWXMAAA7EAAAOxAGVKw4bAAAeLElEQVR4nO3dd7Cl91nY8ee029\r\n vu3XJ3V9vUVr2iGoxlkJHtgDHEYMUF24lDQlzowU7IACEJMziZiQMh4xAgGHAsbCMcS2BkQIqL\r\n bMuWrLbqV9v77u1767nn5A9JRuOobLn7vve8v89nRrMae6TnGY/vPd/ze8973tLB8dlmAABJKe\r\n e9AACQPQEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkS\r\n AACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAA\r\n CQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQ\r\n IAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIA\r\n EAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEA\r\n AAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAA\r\n kSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkS\r\n AACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAA\r\n CQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQ\r\n IAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIA\r\n EAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEA\r\n AAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAA\r\n kSAACQoGreCwDLW73RjNHpeowcX4ix6YUYma4/9+fxhRidrsfUXD3m682YX2zEwmIz5uvP/7nY\r\n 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\r\n AEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAE\r\n iQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQ\r\n AACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAA\r\n CABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACA\r\n BAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABA\r\n kAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkA\r\n AEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAE\r\n iQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQ\r\n AACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAA\r\n CABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACA\r\n BAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABA\r\n kAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABP0/Mnt4GHCINnkA\r\n AAAASUVORK5CYII=\r\nX-SOCIALPROFILE;TYPE=NEXTCLOUD;X-NC-SCOPE=v2-published:http://localhost:180\r\n 90/u/carol\r\nCLOUD:carol@http://localhost:18090\r\nEND:VCARD\r\n','Database:carol.vcf',1796914544,'1d04a242902278586eab9601463c3ffa',11223,'carol');
INSERT INTO `oc_cards` VALUES (6,3,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-alice-contacts-001\r\nFN:Contact001 Example\r\nN:Example;Contact001;;;\r\nEMAIL;TYPE=WORK:c001@example.org\r\nTEL;TYPE=CELL:+4930000001\r\nEND:VCARD\r\n','card-001.vcf',1796914552,'604054d8b9f6a8bfc5bcc39cef63ecf2',175,'card-alice-contacts-001');
INSERT INTO `oc_cards` VALUES (7,3,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-alice-contacts-002\r\nFN:Contact002 Example\r\nN:Example;Contact002;;;\r\nEMAIL;TYPE=WORK:c002@example.org\r\nTEL;TYPE=CELL:+4930000002\r\nEND:VCARD\r\n','card-002.vcf',1796914552,'3eaa33b60061d13261573da5516b4545',175,'card-alice-contacts-002');
INSERT INTO `oc_cards` VALUES (8,3,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-alice-contacts-003\r\nFN:Contact003 Example\r\nN:Example;Contact003;;;\r\nEMAIL;TYPE=WORK:c003@example.org\r\nTEL;TYPE=CELL:+4930000003\r\nEND:VCARD\r\n','card-003.vcf',1796914552,'e8b56c00c963a6ea6f48ef1f9460f663',175,'card-alice-contacts-003');
INSERT INTO `oc_cards` VALUES (9,3,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-alice-contacts-004\r\nFN:Contact004 Example\r\nN:Example;Contact004;;;\r\nEMAIL;TYPE=WORK:c004@example.org\r\nTEL;TYPE=CELL:+4930000004\r\nBDAY:1985-05-14\r\nORG:Example 004;Sales\r\nNOTE:Met at the fair\\, 2025\\nCall back\r\nEND:VCARD\r\n','card-004.vcf',1796914552,'397615515f1a155778f355e2ce13bbce',255,'card-alice-contacts-004');
INSERT INTO `oc_cards` VALUES (10,3,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-alice-contacts-005\r\nFN:Zoë Ünal005 Example\r\nN:Example;Zoë Ünal005;;;\r\nEMAIL;TYPE=WORK:c005@example.org\r\nTEL;TYPE=CELL:+4930000005\r\nEND:VCARD\r\n','card-005.vcf',1796914552,'b0c12e30e70d824156dfffc3d1dbdd40',181,'card-alice-contacts-005');
INSERT INTO `oc_cards` VALUES (11,3,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-alice-contacts-006\r\nFN:Contact006 Example\r\nN:Example;Contact006;;;\r\nEMAIL;TYPE=WORK:c006@example.org\r\nTEL;TYPE=CELL:+4930000006\r\nEND:VCARD\r\n','card-006.vcf',1796914552,'30d56ac4e246484f247779c45422e7a5',175,'card-alice-contacts-006');
INSERT INTO `oc_cards` VALUES (12,3,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-alice-contacts-007\r\nFN:Contact007 Example\r\nN:Example;Contact007;;;\r\nEMAIL;TYPE=WORK:c007@example.org\r\nTEL;TYPE=CELL:+4930000007\r\nEND:VCARD\r\n','card-007.vcf',1796914553,'3de1bc5ee9d5f9e5824ee1eabaf87a9e',175,'card-alice-contacts-007');
INSERT INTO `oc_cards` VALUES (13,3,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-alice-contacts-008\r\nFN:Contact008 Example\r\nN:Example;Contact008;;;\r\nEMAIL;TYPE=WORK:c008@example.org\r\nTEL;TYPE=CELL:+4930000008\r\nBDAY:1985-09-18\r\nORG:Example 008;Sales\r\nNOTE:Met at the fair\\, 2025\\nCall back\r\nEND:VCARD\r\n','card-008.vcf',1796914553,'98429aa8b20dcf69018518cdd95b606c',255,'card-alice-contacts-008');
INSERT INTO `oc_cards` VALUES (14,3,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-alice-contacts-009\r\nFN:Contact009 Example\r\nN:Example;Contact009;;;\r\nEMAIL;TYPE=WORK:c009@example.org\r\nTEL;TYPE=CELL:+4930000009\r\nEND:VCARD\r\n','card-009.vcf',1796914553,'fe819b570920544c002771fc3fe62095',175,'card-alice-contacts-009');
INSERT INTO `oc_cards` VALUES (15,3,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-alice-contacts-010\r\nFN:Zoë Ünal010 Example\r\nN:Example;Zoë Ünal010;;;\r\nEMAIL;TYPE=WORK:c010@example.org\r\nTEL;TYPE=CELL:+4930000010\r\nEND:VCARD\r\n','card-010.vcf',1796914553,'2d7bde9ecfb8aba8031cf0563721dc02',181,'card-alice-contacts-010');
INSERT INTO `oc_cards` VALUES (16,3,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-alice-contacts-011\r\nFN:Contact011 Example\r\nN:Example;Contact011;;;\r\nEMAIL;TYPE=WORK:c011@example.org\r\nTEL;TYPE=CELL:+4930000011\r\nEND:VCARD\r\n','card-011.vcf',1796914553,'fc1b67e6d7907f8290e09838b5989dd4',175,'card-alice-contacts-011');
INSERT INTO `oc_cards` VALUES (17,3,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-alice-contacts-012\r\nFN:Contact012 Example\r\nN:Example;Contact012;;;\r\nEMAIL;TYPE=WORK:c012@example.org\r\nTEL;TYPE=CELL:+4930000012\r\nBDAY:1985-04-13\r\nORG:Example 012;Sales\r\nNOTE:Met at the fair\\, 2025\\nCall back\r\nEND:VCARD\r\n','card-012.vcf',1796914553,'f036c538d70d0aaca5a15a0ed74f993b',255,'card-alice-contacts-012');
INSERT INTO `oc_cards` VALUES (18,6,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-alice-friends-001\r\nFN:Contact001 Example\r\nN:Example;Contact001;;;\r\nEMAIL;TYPE=WORK:c001@example.org\r\nTEL;TYPE=CELL:+4930000001\r\nEND:VCARD\r\n','card-001.vcf',1796914553,'3bcd8d397b695d2369c52dd017d2bb4c',174,'card-alice-friends-001');
INSERT INTO `oc_cards` VALUES (19,6,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-alice-friends-002\r\nFN:Contact002 Example\r\nN:Example;Contact002;;;\r\nEMAIL;TYPE=WORK:c002@example.org\r\nTEL;TYPE=CELL:+4930000002\r\nEND:VCARD\r\n','card-002.vcf',1796914554,'707c0c81abbc5e2277974393c42db5db',174,'card-alice-friends-002');
INSERT INTO `oc_cards` VALUES (20,6,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-alice-friends-003\r\nFN:Contact003 Example\r\nN:Example;Contact003;;;\r\nEMAIL;TYPE=WORK:c003@example.org\r\nTEL;TYPE=CELL:+4930000003\r\nEND:VCARD\r\n','card-003.vcf',1796914554,'ebb36d6378468035973a3d099e5734eb',174,'card-alice-friends-003');
INSERT INTO `oc_cards` VALUES (21,6,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-alice-friends-004\r\nFN:Contact004 Example\r\nN:Example;Contact004;;;\r\nEMAIL;TYPE=WORK:c004@example.org\r\nTEL;TYPE=CELL:+4930000004\r\nBDAY:1985-05-14\r\nORG:Example 004;Sales\r\nNOTE:Met at the fair\\, 2025\\nCall back\r\nEND:VCARD\r\n','card-004.vcf',1796914554,'bf201d5b7d1f31a816bedc4ae31bb0ff',254,'card-alice-friends-004');
INSERT INTO `oc_cards` VALUES (22,6,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-alice-friends-005\r\nFN:Zoë Ünal005 Example\r\nN:Example;Zoë Ünal005;;;\r\nEMAIL;TYPE=WORK:c005@example.org\r\nTEL;TYPE=CELL:+4930000005\r\nEND:VCARD\r\n','card-005.vcf',1796914554,'fe8bf7f4064bd941704082e39a19dbad',180,'card-alice-friends-005');
INSERT INTO `oc_cards` VALUES (23,4,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-bob-contacts-001\r\nFN:Contact001 Example\r\nN:Example;Contact001;;;\r\nEMAIL;TYPE=WORK:c001@example.org\r\nTEL;TYPE=CELL:+4930000001\r\nEND:VCARD\r\n','card-001.vcf',1796914554,'d515da70de083d2369045e7f72299db3',173,'card-bob-contacts-001');
INSERT INTO `oc_cards` VALUES (24,4,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-bob-contacts-002\r\nFN:Contact002 Example\r\nN:Example;Contact002;;;\r\nEMAIL;TYPE=WORK:c002@example.org\r\nTEL;TYPE=CELL:+4930000002\r\nEND:VCARD\r\n','card-002.vcf',1796914554,'4414ff3c57d0dcacf0cfaa52d6389d1e',173,'card-bob-contacts-002');
INSERT INTO `oc_cards` VALUES (25,4,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-bob-contacts-003\r\nFN:Contact003 Example\r\nN:Example;Contact003;;;\r\nEMAIL;TYPE=WORK:c003@example.org\r\nTEL;TYPE=CELL:+4930000003\r\nEND:VCARD\r\n','card-003.vcf',1796914554,'d2d2bf08b2a17f2f0d604c534b446bc6',173,'card-bob-contacts-003');
/*!40000 ALTER TABLE `oc_cards` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `oc_cards_properties`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `oc_cards_properties` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `addressbookid` bigint(20) NOT NULL DEFAULT 0,
  `cardid` bigint(20) unsigned NOT NULL DEFAULT 0,
  `name` varchar(64) DEFAULT NULL,
  `value` varchar(255) DEFAULT NULL,
  `preferred` int(11) NOT NULL DEFAULT 1,
  PRIMARY KEY (`id`),
  KEY `card_contactid_index` (`cardid`),
  KEY `card_name_index` (`name`),
  KEY `card_value_index` (`value`),
  KEY `cards_prop_abid_name_value` (`addressbookid`,`name`,`value`)
) ENGINE=InnoDB AUTO_INCREMENT=187 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `oc_cards_properties` WRITE;
/*!40000 ALTER TABLE `oc_cards_properties` DISABLE KEYS */;
INSERT INTO `oc_cards_properties` VALUES (21,1,2,'UID','alice',0);
INSERT INTO `oc_cards_properties` VALUES (22,1,2,'FN','Alice',0);
INSERT INTO `oc_cards_properties` VALUES (23,1,2,'N','Alice;;;;',0);
INSERT INTO `oc_cards_properties` VALUES (24,1,2,'EMAIL','alice@example.org',0);
INSERT INTO `oc_cards_properties` VALUES (25,1,2,'X-SOCIALPROFILE','http://localhost:18090/u/alice',0);
INSERT INTO `oc_cards_properties` VALUES (26,1,2,'CLOUD','alice@http://localhost:18090',0);
INSERT INTO `oc_cards_properties` VALUES (37,1,3,'UID','bob',0);
INSERT INTO `oc_cards_properties` VALUES (38,1,3,'FN','Bob',0);
INSERT INTO `oc_cards_properties` VALUES (39,1,3,'N','Bob;;;;',0);
INSERT INTO `oc_cards_properties` VALUES (40,1,3,'EMAIL','bob@example.org',0);
INSERT INTO `oc_cards_properties` VALUES (41,1,3,'X-SOCIALPROFILE','http://localhost:18090/u/bob',0);
INSERT INTO `oc_cards_properties` VALUES (42,1,3,'CLOUD','bob@http://localhost:18090',0);
INSERT INTO `oc_cards_properties` VALUES (53,1,4,'UID','carol',0);
INSERT INTO `oc_cards_properties` VALUES (54,1,4,'FN','Carol',0);
INSERT INTO `oc_cards_properties` VALUES (55,1,4,'N','Carol;;;;',0);
INSERT INTO `oc_cards_properties` VALUES (56,1,4,'EMAIL','carol@example.org',0);
INSERT INTO `oc_cards_properties` VALUES (57,1,4,'X-SOCIALPROFILE','http://localhost:18090/u/carol',0);
INSERT INTO `oc_cards_properties` VALUES (58,1,4,'CLOUD','carol@http://localhost:18090',0);
INSERT INTO `oc_cards_properties` VALUES (75,3,6,'UID','card-alice-contacts-001',0);
INSERT INTO `oc_cards_properties` VALUES (76,3,6,'FN','Contact001 Example',0);
INSERT INTO `oc_cards_properties` VALUES (77,3,6,'N','Example;Contact001;;;',0);
INSERT INTO `oc_cards_properties` VALUES (78,3,6,'EMAIL','c001@example.org',0);
INSERT INTO `oc_cards_properties` VALUES (79,3,6,'TEL','+4930000001',0);
INSERT INTO `oc_cards_properties` VALUES (80,3,7,'UID','card-alice-contacts-002',0);
INSERT INTO `oc_cards_properties` VALUES (81,3,7,'FN','Contact002 Example',0);
INSERT INTO `oc_cards_properties` VALUES (82,3,7,'N','Example;Contact002;;;',0);
INSERT INTO `oc_cards_properties` VALUES (83,3,7,'EMAIL','c002@example.org',0);
INSERT INTO `oc_cards_properties` VALUES (84,3,7,'TEL','+4930000002',0);
INSERT INTO `oc_cards_properties` VALUES (85,3,8,'UID','card-alice-contacts-003',0);
INSERT INTO `oc_cards_properties` VALUES (86,3,8,'FN','Contact003 Example',0);
INSERT INTO `oc_cards_properties` VALUES (87,3,8,'N','Example;Contact003;;;',0);
INSERT INTO `oc_cards_properties` VALUES (88,3,8,'EMAIL','c003@example.org',0);
INSERT INTO `oc_cards_properties` VALUES (89,3,8,'TEL','+4930000003',0);
INSERT INTO `oc_cards_properties` VALUES (90,3,9,'UID','card-alice-contacts-004',0);
INSERT INTO `oc_cards_properties` VALUES (91,3,9,'FN','Contact004 Example',0);
INSERT INTO `oc_cards_properties` VALUES (92,3,9,'N','Example;Contact004;;;',0);
INSERT INTO `oc_cards_properties` VALUES (93,3,9,'EMAIL','c004@example.org',0);
INSERT INTO `oc_cards_properties` VALUES (94,3,9,'TEL','+4930000004',0);
INSERT INTO `oc_cards_properties` VALUES (95,3,9,'BDAY','1985-05-14',0);
INSERT INTO `oc_cards_properties` VALUES (96,3,9,'ORG','Example 004;Sales',0);
INSERT INTO `oc_cards_properties` VALUES (97,3,9,'NOTE','Met at the fair, 2025\nCall back',0);
INSERT INTO `oc_cards_properties` VALUES (98,3,10,'UID','card-alice-contacts-005',0);
INSERT INTO `oc_cards_properties` VALUES (99,3,10,'FN','Zoë Ünal005 Example',0);
INSERT INTO `oc_cards_properties` VALUES (100,3,10,'N','Example;Zoë Ünal005;;;',0);
INSERT INTO `oc_cards_properties` VALUES (101,3,10,'EMAIL','c005@example.org',0);
INSERT INTO `oc_cards_properties` VALUES (102,3,10,'TEL','+4930000005',0);
INSERT INTO `oc_cards_properties` VALUES (103,3,11,'UID','card-alice-contacts-006',0);
INSERT INTO `oc_cards_properties` VALUES (104,3,11,'FN','Contact006 Example',0);
INSERT INTO `oc_cards_properties` VALUES (105,3,11,'N','Example;Contact006;;;',0);
INSERT INTO `oc_cards_properties` VALUES (106,3,11,'EMAIL','c006@example.org',0);
INSERT INTO `oc_cards_properties` VALUES (107,3,11,'TEL','+4930000006',0);
INSERT INTO `oc_cards_properties` VALUES (108,3,12,'UID','card-alice-contacts-007',0);
INSERT INTO `oc_cards_properties` VALUES (109,3,12,'FN','Contact007 Example',0);
INSERT INTO `oc_cards_properties` VALUES (110,3,12,'N','Example;Contact007;;;',0);
INSERT INTO `oc_cards_properties` VALUES (111,3,12,'EMAIL','c007@example.org',0);
INSERT INTO `oc_cards_properties` VALUES (112,3,12,'TEL','+4930000007',0);
INSERT INTO `oc_cards_properties` VALUES (113,3,13,'UID','card-alice-contacts-008',0);
INSERT INTO `oc_cards_properties` VALUES (114,3,13,'FN','Contact008 Example',0);
INSERT INTO `oc_cards_properties` VALUES (115,3,13,'N','Example;Contact008;;;',0);
INSERT INTO `oc_cards_properties` VALUES (116,3,13,'EMAIL','c008@example.org',0);
INSERT INTO `oc_cards_properties` VALUES (117,3,13,'TEL','+4930000008',0);
INSERT INTO `oc_cards_properties` VALUES (118,3,13,'BDAY','1985-09-18',0);
INSERT INTO `oc_cards_properties` VALUES (119,3,13,'ORG','Example 008;Sales',0);
INSERT INTO `oc_cards_properties` VALUES (120,3,13,'NOTE','Met at the fair, 2025\nCall back',0);
INSERT INTO `oc_cards_properties` VALUES (121,3,14,'UID','card-alice-contacts-009',0);
INSERT INTO `oc_cards_properties` VALUES (122,3,14,'FN','Contact009 Example',0);
INSERT INTO `oc_cards_properties` VALUES (123,3,14,'N','Example;Contact009;;;',0);
INSERT INTO `oc_cards_properties` VALUES (124,3,14,'EMAIL','c009@example.org',0);
INSERT INTO `oc_cards_properties` VALUES (125,3,14,'TEL','+4930000009',0);
INSERT INTO `oc_cards_properties` VALUES (126,3,15,'UID','card-alice-contacts-010',0);
INSERT INTO `oc_cards_properties` VALUES (127,3,15,'FN','Zoë Ünal010 Example',0);
INSERT INTO `oc_cards_properties` VALUES (128,3,15,'N','Example;Zoë Ünal010;;;',0);
INSERT INTO `oc_cards_properties` VALUES (129,3,15,'EMAIL','c010@example.org',0);
INSERT INTO `oc_cards_properties` VALUES (130,3,15,'TEL','+4930000010',0);
INSERT INTO `oc_cards_properties` VALUES (131,3,16,'UID','card-alice-contacts-011',0);
INSERT INTO `oc_cards_properties` VALUES (132,3,16,'FN','Contact011 Example',0);
INSERT INTO `oc_cards_properties` VALUES (133,3,16,'N','Example;Contact011;;;',0);
INSERT INTO `oc_cards_properties` VALUES (134,3,16,'EMAIL','c011@example.org',0);
INSERT INTO `oc_cards_properties` VALUES (135,3,16,'TEL','+4930000011',0);
INSERT INTO `oc_cards_properties` VALUES (136,3,17,'UID','card-alice-contacts-012',0);
INSERT INTO `oc_cards_properties` VALUES (137,3,17,'FN','Contact012 Example',0);
INSERT INTO `oc_cards_properties` VALUES (138,3,17,'N','Example;Contact012;;;',0);
INSERT INTO `oc_cards_properties` VALUES (139,3,17,'EMAIL','c012@example.org',0);
INSERT INTO `oc_cards_properties` VALUES (140,3,17,'TEL','+4930000012',0);
INSERT INTO `oc_cards_properties` VALUES (141,3,17,'BDAY','1985-04-13',0);
INSERT INTO `oc_cards_properties` VALUES (142,3,17,'ORG','Example 012;Sales',0);
INSERT INTO `oc_cards_properties` VALUES (143,3,17,'NOTE','Met at the fair, 2025\nCall back',0);
INSERT INTO `oc_cards_properties` VALUES (144,6,18,'UID','card-alice-friends-001',0);
INSERT INTO `oc_cards_properties` VALUES (145,6,18,'FN','Contact001 Example',0);
INSERT INTO `oc_cards_properties` VALUES (146,6,18,'N','Example;Contact001;;;',0);
INSERT INTO `oc_cards_properties` VALUES (147,6,18,'EMAIL','c001@example.org',0);
INSERT INTO `oc_cards_properties` VALUES (148,6,18,'TEL','+4930000001',0);
INSERT INTO `oc_cards_properties` VALUES (149,6,19,'UID','card-alice-friends-002',0);
INSERT INTO `oc_cards_properties` VALUES (150,6,19,'FN','Contact002 Example',0);
INSERT INTO `oc_cards_properties` VALUES (151,6,19,'N','Example;Contact002;;;',0);
INSERT INTO `oc_cards_properties` VALUES (152,6,19,'EMAIL','c002@example.org',0);
INSERT INTO `oc_cards_properties` VALUES (153,6,19,'TEL','+4930000002',0);
INSERT INTO `oc_cards_properties` VALUES (154,6,20,'UID','card-alice-friends-003',0);
INSERT INTO `oc_cards_properties` VALUES (155,6,20,'FN','Contact003 Example',0);
INSERT INTO `oc_cards_properties` VALUES (156,6,20,'N','Example;Contact003;;;',0);
INSERT INTO `oc_cards_properties` VALUES (157,6,20,'EMAIL','c003@example.org',0);
INSERT INTO `oc_cards_properties` VALUES (158,6,20,'TEL','+4930000003',0);
INSERT INTO `oc_cards_properties` VALUES (159,6,21,'UID','card-alice-friends-004',0);
INSERT INTO `oc_cards_properties` VALUES (160,6,21,'FN','Contact004 Example',0);
INSERT INTO `oc_cards_properties` VALUES (161,6,21,'N','Example;Contact004;;;',0);
INSERT INTO `oc_cards_properties` VALUES (162,6,21,'EMAIL','c004@example.org',0);
INSERT INTO `oc_cards_properties` VALUES (163,6,21,'TEL','+4930000004',0);
INSERT INTO `oc_cards_properties` VALUES (164,6,21,'BDAY','1985-05-14',0);
INSERT INTO `oc_cards_properties` VALUES (165,6,21,'ORG','Example 004;Sales',0);
INSERT INTO `oc_cards_properties` VALUES (166,6,21,'NOTE','Met at the fair, 2025\nCall back',0);
INSERT INTO `oc_cards_properties` VALUES (167,6,22,'UID','card-alice-friends-005',0);
INSERT INTO `oc_cards_properties` VALUES (168,6,22,'FN','Zoë Ünal005 Example',0);
INSERT INTO `oc_cards_properties` VALUES (169,6,22,'N','Example;Zoë Ünal005;;;',0);
INSERT INTO `oc_cards_properties` VALUES (170,6,22,'EMAIL','c005@example.org',0);
INSERT INTO `oc_cards_properties` VALUES (171,6,22,'TEL','+4930000005',0);
INSERT INTO `oc_cards_properties` VALUES (172,4,23,'UID','card-bob-contacts-001',0);
INSERT INTO `oc_cards_properties` VALUES (173,4,23,'FN','Contact001 Example',0);
INSERT INTO `oc_cards_properties` VALUES (174,4,23,'N','Example;Contact001;;;',0);
INSERT INTO `oc_cards_properties` VALUES (175,4,23,'EMAIL','c001@example.org',0);
INSERT INTO `oc_cards_properties` VALUES (176,4,23,'TEL','+4930000001',0);
INSERT INTO `oc_cards_properties` VALUES (177,4,24,'UID','card-bob-contacts-002',0);
INSERT INTO `oc_cards_properties` VALUES (178,4,24,'FN','Contact002 Example',0);
INSERT INTO `oc_cards_properties` VALUES (179,4,24,'N','Example;Contact002;;;',0);
INSERT INTO `oc_cards_properties` VALUES (180,4,24,'EMAIL','c002@example.org',0);
INSERT INTO `oc_cards_properties` VALUES (181,4,24,'TEL','+4930000002',0);
INSERT INTO `oc_cards_properties` VALUES (182,4,25,'UID','card-bob-contacts-003',0);
INSERT INTO `oc_cards_properties` VALUES (183,4,25,'FN','Contact003 Example',0);
INSERT INTO `oc_cards_properties` VALUES (184,4,25,'N','Example;Contact003;;;',0);
INSERT INTO `oc_cards_properties` VALUES (185,4,25,'EMAIL','c003@example.org',0);
INSERT INTO `oc_cards_properties` VALUES (186,4,25,'TEL','+4930000003',0);
/*!40000 ALTER TABLE `oc_cards_properties` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `oc_addressbookchanges`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `oc_addressbookchanges` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `uri` varchar(255) DEFAULT NULL,
  `synctoken` int(10) unsigned NOT NULL DEFAULT 1,
  `addressbookid` bigint(20) NOT NULL,
  `operation` smallint(6) NOT NULL,
  `created_at` int(11) NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  KEY `addressbookid_synctoken` (`addressbookid`,`synctoken`)
) ENGINE=InnoDB AUTO_INCREMENT=36 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `oc_addressbookchanges` WRITE;
/*!40000 ALTER TABLE `oc_addressbookchanges` DISABLE KEYS */;
INSERT INTO `oc_addressbookchanges` VALUES (1,'default',1,2,1,1796914537);
INSERT INTO `oc_addressbookchanges` VALUES (2,'default',2,2,3,1796914542);
INSERT INTO `oc_addressbookchanges` VALUES (3,'Database:alice.vcf',1,1,1,1796914543);
INSERT INTO `oc_addressbookchanges` VALUES (4,'Database:alice.vcf',2,1,2,1796914543);
INSERT INTO `oc_addressbookchanges` VALUES (5,'Database:alice.vcf',3,1,2,1796914543);
INSERT INTO `oc_addressbookchanges` VALUES (6,'Database:bob.vcf',4,1,1,1796914543);
INSERT INTO `oc_addressbookchanges` VALUES (7,'Database:bob.vcf',5,1,2,1796914544);
INSERT INTO `oc_addressbookchanges` VALUES (8,'Database:bob.vcf',6,1,2,1796914544);
INSERT INTO `oc_addressbookchanges` VALUES (9,'Database:carol.vcf',7,1,1,1796914544);
INSERT INTO `oc_addressbookchanges` VALUES (10,'Database:carol.vcf',8,1,2,1796914544);
INSERT INTO `oc_addressbookchanges` VALUES (11,'Database:carol.vcf',9,1,2,1796914544);
INSERT INTO `oc_addressbookchanges` VALUES (12,'Database:dave.vcf',10,1,1,1796914545);
INSERT INTO `oc_addressbookchanges` VALUES (13,'Database:dave.vcf',11,1,2,1796914545);
INSERT INTO `oc_addressbookchanges` VALUES (14,'Database:dave.vcf',12,1,2,1796914545);
INSERT INTO `oc_addressbookchanges` VALUES (15,'Database:dave.vcf',13,1,3,1796914546);
INSERT INTO `oc_addressbookchanges` VALUES (16,'card-001.vcf',1,3,1,1796914552);
INSERT INTO `oc_addressbookchanges` VALUES (17,'card-002.vcf',2,3,1,1796914552);
INSERT INTO `oc_addressbookchanges` VALUES (18,'card-003.vcf',3,3,1,1796914552);
INSERT INTO `oc_addressbookchanges` VALUES (19,'card-004.vcf',4,3,1,1796914552);
INSERT INTO `oc_addressbookchanges` VALUES (20,'card-005.vcf',5,3,1,1796914552);
INSERT INTO `oc_addressbookchanges` VALUES (21,'card-006.vcf',6,3,1,1796914552);
INSERT INTO `oc_addressbookchanges` VALUES (22,'card-007.vcf',7,3,1,1796914553);
INSERT INTO `oc_addressbookchanges` VALUES (23,'card-008.vcf',8,3,1,1796914553);
INSERT INTO `oc_addressbookchanges` VALUES (24,'card-009.vcf',9,3,1,1796914553);
INSERT INTO `oc_addressbookchanges` VALUES (25,'card-010.vcf',10,3,1,1796914553);
INSERT INTO `oc_addressbookchanges` VALUES (26,'card-011.vcf',11,3,1,1796914553);
INSERT INTO `oc_addressbookchanges` VALUES (27,'card-012.vcf',12,3,1,1796914553);
INSERT INTO `oc_addressbookchanges` VALUES (28,'card-001.vcf',1,6,1,1796914553);
INSERT INTO `oc_addressbookchanges` VALUES (29,'card-002.vcf',2,6,1,1796914554);
INSERT INTO `oc_addressbookchanges` VALUES (30,'card-003.vcf',3,6,1,1796914554);
INSERT INTO `oc_addressbookchanges` VALUES (31,'card-004.vcf',4,6,1,1796914554);
INSERT INTO `oc_addressbookchanges` VALUES (32,'card-005.vcf',5,6,1,1796914554);
INSERT INTO `oc_addressbookchanges` VALUES (33,'card-001.vcf',1,4,1,1796914554);
INSERT INTO `oc_addressbookchanges` VALUES (34,'card-002.vcf',2,4,1,1796914554);
INSERT INTO `oc_addressbookchanges` VALUES (35,'card-003.vcf',3,4,1,1796914554);
/*!40000 ALTER TABLE `oc_addressbookchanges` ENABLE KEYS */;
UNLOCK TABLES;
DROP TABLE IF EXISTS `oc_authtoken`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!40101 SET character_set_client = utf8mb4 */;
CREATE TABLE `oc_authtoken` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `uid` varchar(64) NOT NULL DEFAULT '',
  `login_name` varchar(255) NOT NULL DEFAULT '',
  `password` longtext DEFAULT NULL,
  `name` longtext NOT NULL DEFAULT '',
  `token` varchar(200) NOT NULL DEFAULT '',
  `type` smallint(5) unsigned DEFAULT 0,
  `remember` smallint(5) unsigned DEFAULT 0,
  `last_activity` int(10) unsigned DEFAULT 0,
  `last_check` int(10) unsigned DEFAULT 0,
  `scope` longtext DEFAULT NULL,
  `expires` int(10) unsigned DEFAULT NULL,
  `private_key` longtext DEFAULT NULL,
  `public_key` longtext DEFAULT NULL,
  `version` smallint(5) unsigned NOT NULL DEFAULT 1,
  `password_invalid` tinyint(1) DEFAULT 0,
  `password_hash` varchar(255) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `authtoken_token_index` (`token`),
  KEY `authtoken_last_activity_idx` (`last_activity`),
  KEY `authtoken_uid_index` (`uid`)
) ENGINE=InnoDB AUTO_INCREMENT=4 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
/*!40101 SET character_set_client = @saved_cs_client */;

LOCK TABLES `oc_authtoken` WRITE;
/*!40000 ALTER TABLE `oc_authtoken` DISABLE KEYS */;
INSERT INTO `oc_authtoken` VALUES (1,'alice','alice','AN2Ez1vYzcistsI/cky3WuPnEF7PURZY7v01iw7IqNiZNWycLBrZJKGhHlIQO6HIwnuPwhWK2c2+4xl+NOjfxhXozleq0tIWFTjtNzLk7reM4NiEbvSNFAAyLYzHw6p1lHmkb++lT7TlMM6bZRIKJAw/pG4h9KPk9Q5S/8i9s750ssS3LZePzJGepg9B+Yt1h7X6XFWGj9igo3cdCA70COilKGOXW+SzbcWYA28kNBrXmPPmYyZrqwMtp8a1BB+IzZeZl+rtNqt2uHpBvqCV906d9XNkSUbHtM+nrj2QtFwMh+zf1R8AGRqQoBzOt02a0/g5X6pCN8OfxZpZ27Dbdw==','Phone One','af33d79b26689997c6030aeb15f983e641cdff0a846d727793a5652873880f200e2358da70e88decc4c3b994cd6e3f6eada4c169c9824a7bab7946d2dcc26fd0',1,0,1796914555,1796914555,NULL,NULL,'c388f60868ee35255be2d81b6dcb616577608e7abeb7e167f91693e9821b1a7bc9f96f33a029b042534971a2b8e615c1f7c5c23149edc3dfe3025a504a32d321478d24c2098b838120ed86e314357d35195233f96daf6313b4f89b92a656c0e8e848810ec74d16cb1bea2915c7899ef5b8ca6518295b5c67ace0750608b849ebf4f9400d61263e0c733852f7b683aea830a1374ee5875fb8658aee91d8d50315f8502ba55b34d6d1837518fdbcef13386561ccec8b8c1c57830c5a8a91c7973c2dfd9bbe26da48b05ad1f3df74e26f65ffe822e62c15124e55bac047b02adc7ca4768abfd5d95cc8361aa90d4a56c6c684ef32504bba8ffbc5054771b2ec67e9e9705aa08cbac33c47f347f602593acaab41ee19d14a91ba88e96daf978c8a8c5773abbc7a4cc1a4bed6ad371a81d16088c8afa94f5a81ab267e03ae63e9923d751470c36b3537f9a08fde35f0f700a86c21b66425922179115ea37b11828addbe20e99e5e2c1de2963536f67ba4f49f14ef424fdeced863bf008cbb70a384a34933c8e9d8bbcd6c01b8d83cb200195f0df075772d8a9281d6486274989a66dd24552ca03d2718b4b7ed903ec1353bbdb0b60ad0323c8a4927e3177f72e7e7ba8c14fa5bb89a6cb41ac4b048f41f37a3801b7243a9fdaacfd5e37ed4f7ab0743165abcf88db1d5bc6af496642f144ff68af5501480633b8f1b3367a0aecbd8f480cf6718b08c9390d79e1c56663aea5e75168e04b1f98f70c8168f70e9e4bb13f3ca1f29beba3306d64d5691a3f7a558c3df136350674796e32e9707f88547aed1a641f9e7b6c736f113267a7ff05b7a88b5aeb27dec2569c836e8e05450b88969d96c6732e713d7128f24bc57a2e4cb96f74e8ba14714ddd4f967a15abc5d669f7f0eba35d44e8fa62edb77c06c70b887045b27caa843896822c869a17e8c165f218ad51b46c312d9d8af34803371ca0a5a4d8591a8fa999b958d1d5d04c8ddfb3167d2e6a3735c9324a7ceb71f8a2b980dd018e7b0aaaeba533df46a33b4cb483d1c55b507455c865bf9ce241c4ae52ce32ee65c1cab476817294cb81b0058cf79909b5628cd61925ae09ba7940395ee6c0277a1a650697b85937aba2a860a0739c9c0199c3f8223cd42d7010ba0527401c66c390e1714a972506fb706657ccd3ce34be9439934528ecc41c26a803f4bdbb5499fe2f0800d07e252b00e9669a534e2c84fed551b5ea1370fd3e109f808f10c7be1b3671b2db76c1afb5af3e8bfb3797a06f6a30d96602463ccb02f1c1deeda0db628be6012af0d4c90655179fa7bb4397fdeffeb3800623fb9189f32a31090e513b485f4a10792fe6c2ec9f2aa1e829a9bc5e8426110fcc8a0974aefc9b7ff72839c051b78e55b838e982bda98735b8f9fe511f6b9127a2258029bb9f9caeb88a1fc0fdbb236fee2965f285bc0425c0369616eec3838a736e06dab1adc7f5e7e358050f412dd82fcf75ffe43067da4e4f2e52ecaa808606efd622618bc8eb631541d0ba4cbae42301ffe1a8dcfdf35245a73b43fc4bdc362b209c9b43b367e122b86e195ea1b946faa1b2e3d285cfb10277492fc0e7526f7d846cf75808f73d6229617aca8e6ad372affe7af0be40cc113211dd79107e58cc93377ca014143516ed2cd3337c5b5586954290487473b4ce67b2597662d44e686285f1a887c2945d5a7158bf0fdc7b0a2c1918dddc823d6a1961dae41521560809ba587ab67beef0eaa7c5d58b947cd51b17a0a5256d2b714ca05c84a0f0f555056934611b38db80107a1dba3fa58dff8294878070cbc8901e950051198bf043888fbb95ad6487b057e04c10eb4505daca14043fc37088782970cc1ba0ca87d5dc633992675b79978cd49c29e81c60c0b807e1d49faebd3c6d65c54c6f4516f364a134ab6c89f4f1df62f923d38624e11802621c7501a223e9370d1fa4e4c60ac292590a23a402b1427f4111eef0c097a1bb02deef7328c58763ce666c504d6e5578bc0bc14875ee9eec6731d0173002a0776d10fe69db009e805c72b6498a135262bdeb586f39f68766e94849aae508254a3a52663f22918b340247a2a7785b13aa4c7d510f62ec327a2578ea55cf11803fced835882b9b6e3493d67a8316cb9722823971af0a543b71f0cf7422c07a00674cec1b966a3fceddf1013522be1620cf796326f07fce1e4344c7d8cf00a71b193118b86c870de3914dbf912b19fb18d9e3233b2977094759de4ca2c73ce8e8e1fb161ef3807d08fcda8744ed4c1817c75b99720838b7b3ad9754549d32524168c7a0e22bd2d307bebaf10c1f17c3d0ceb1dae994a9313d0e80c4aaa049a0371b5e6ec3ee27e7d2e0ff941132ecf7510a89cfa3ae6a9055097a063ba8e746f6eaa86d282e89fe0e6105ccbf0bb3ef0242c47|830a940b2b197e5846d405b288a8b5ad|c81c7e02b74b7d07521a4b9d684231de62c886191e16986b087a36fb3ada5745665df043db0ae0a7bd9da1905e90cf5c2650ec8c8d5d452b311a84c92f6e4de4|3','-----BEGIN PUBLIC KEY-----\nMIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAqUQRSZ2G0HPT/qmqaR4B\nbTSfnbOoR+P/90kkk9hhSCw1n7MPXiK06mH5POTr0VVPE3TRodEjW69HUdfphviE\n/kmuJCPV1g5X+yq5qWwserxfofS0z0uagUP/yPaywREsVd+ZT2rl5XhL5m7WDq8z\nGKU/qB/mXkV3LAmDUac1XbE3A8CezPsmzLnHwWKrMcDsx4OfmO3IkIMNbbxmEn5a\nxOKMgn2rb/p5yW2V1ZjDK2u7O2xXJMaKu2gwK1SFkBJKTNckLCCSuFfKruDzsoRx\n95nRhCwZ8xjMv/FOR6LLiYmhMfNw2ittpjfXGoQnrbksOsQ+E0ajcck8dq5EJ8SW\n+wIDAQAB\n-----END PUBLIC KEY-----\n',2,0,'3|$argon2id$v=19$m=65536,t=4,p=1$SzFxT1NBZmRwVklZc0EwQg$YhdaaN2DhZb8AeoCiOnZm2kK/RFzPevFpln32/Tpj7M');
INSERT INTO `oc_authtoken` VALUES (2,'alice','alice','TUqsV4yfRmMZwT36KevRTs9rc2mMU9E7bqdeEaWwGXwrHnstoOHhdCSD0KfNUbRqqPmFK9FF4myCXicZDUAT5E+5yheAQmOhn4/sYqq3CNt3ogryWVimpDRx8nIK7FAnhh7z8ewcxEcAc8Sbo5ep7c0nD39sLTdybGwx/F72k/xTfZU05e1+NnAE2ENngquoa0IE6Obdpmwffk9M7g4AeRkCWqO/t9MGEltTdyBAiNa7PxLVWg4cJwtEqEU+KKkaef3Xc35cisCFaZFqi2H13Ni9GKZwJ7TqBj3DV4MytGygWfCUK/SYEk29zOYfm9oeDneAk6o2GnwS5f0PES//4w==','DAVx5 on Pixel','1ce33c014b60c07b85ad7836e230c6af2a328fde8c8aec3302021526cc246c2549c27d4784c64c9ff36f34890266f6f15b577820eef8f48e0e490b34c603ffd5',1,0,1796914555,1796914555,NULL,NULL,'3d1364434d3c9c5f6929bcfb949110d73ab1b2719c14b5bcec9da6a59a66b4a75a364fd78efdb207402d567f88b4f791c690a12ee170947a16714c69767fc594549ec01d034227aa9761ead4ba36119a6cef4e3b2e73f6ce1169a016e6bc3681763e962f294cdce972fe80b6ffa840195136aa985ce5056f12a84fbc73781dc5b2e7925ecdc33575cddb5361977c15c025538e1e00a76cb6580ec1bb8b88870b0b49dcedd8dbbc195d918456230d93ec23487f5edf02f04ebd92513cd8295c57500986cca61c9557f0769dd9c2b53bd098b9d8eee60e9db109addeb55430f0ba70653a053accdcddcab4e86e27c7b25931cdd9a45af2c257859a896fab515e4a38ef715986bc2752e05e523feeb58956fb411578246d6e1cad6abbf51f90be7847dc2bbbc56c40de1860e70b2765b2f97a7aa186446db0ef504cbede6f966beb8db8956c02ff2f6d31ca35f9ee5caf3ba7c886a65bf546e972dd272e23e1124289304e9cb3455a610d57fb56f518bac5dd43584c47b5fc57eac8e5bf9d4d9331147b81985843bfe316ed41e85b54148abd4032e8b49b75fdef84768eb8601cb20b4ee5273ecb1efee1a6f4a42c336b300ab0f1ca7b9988baa4ec2a43ec06c299713fec8172409d87b048ffd9e8f137c3a4865fa073e193179647b459cf9b44ed7fe7b9a2ede27b7eb89de582f13182a93b476caeea8e3a8371aa268c3b789b08d62c0e4449cc55137e92b71b25a39e5c1fe5d9dd070ffc9bcf1f831ac299ce247973e6bc9573fc1cfd679776b88325d25e2d95b83b229bb7c19a1e2934655090edac53eafe4be5db54049f0be423a5554f4b02529c7380c7ff9291c3c3b9c5c3788a1231561fa988fc40725cd50f5b4e270a96e45b2ef0133b8c0f309b44ce06b460e212df51ca7dc1e78cd3067085388788c671eef9d5c4a78855819bd98c90d4229527cd0ea22c4838552fe1f5014e282a947b2e5384287badd755e364746bab42956ef2a4789f83e67667cf55c88d6e98b67f9733440eb06a068205184c93dce3903b91564fa8a36c57ddca565957e0aa013ad9ecf65a3b626bc802d7f39356d2b956a8902f52967a6e95cfe79eec1e4d7a8a66abcd5299287b70671b3476968f9982ea8a4a6c0624667e7bc1df6bf4d8a47dbe7e6864eb670cc8d1c2828aa4c9f740abfd3626ea9649b53ee747e74237d180638f957d87349d1076017aa99f71793a2a7d01cd2f0212cd92df00ace205590cd3ad8ffdb0ace154450408c7552fab16c0da11c164fa31443305ba1028e21542719139a99065c8f6987641044e0f7e435379387ba06f9c6585e30023078fd6bc2d1b089cc38cca122f935be2b15b86e669814bc2d82734d60d11819a9f6beb11ee4d888e6282ca5731ae7066261e93df05fc1535c8ecae90ff882a43927732ca5a5902626c0f54985f3c7f8f6a1b5600f255123b3a3b9185e2d4e1902b8acd50c7c6456499e91d6394d084dfb2b61e5293a4c6b466865f2e004a95e7b128991f84a866e6df587542fd43a4674b4dc0b9920f1f9e1bbdf219284ee02b07a8f180c3c0f6e85df76962fc74dbc8f3eb5957ba9743edc93596fafc5f4671c95360da75dad875612c6f82a6c31cc5342fdaae5ec82e6d7a106e3692c212fbb93ad2322e8a08f28c1c8d8d96c438a2b34186708402604c7650f919ec994f9faf86eb971e98c1d7027eec2e8fac2ac7fdf3100dcaf2588a70fb8a2346912ddf732aa123922a09c0f09c20ad67e9d41f5f952fc0adae185f8c09ec8a19ca70650fa5b814077539be306cc18b47d3dd3ba8010d87ac0f55a0fa5380915674ab9a4648316d1d0c636f4ee20b4ba784060315c7e6cb75f190329580be0849d59d6e5cc17335543f8577e44d2ac263f2a48497921d595cc3c761a1fae617611bd9f09cd0789536816b744419da76ffaa0f8bf62a03bf2e261ed299d60c04e135ea22b40337d36c4cf9b2b859f4105fd24f8cf7d15fea2cd220506f52a3248df72a7a69b7ae901929905722ab865b89cf9053ac34436e7c77fdbb213d2351d8d6c423063f81238bc1d433c84c05bbe5c39e6bbe95306fdaf2cfff42c78fb31a76ffd6d788e7579faaa1d03fcaee57fba5febcfee67368fd6827244dcb37e0347bc1f91b1ddac594e825e55090bb34db2874e194b3ab153e877d01e758cbe1a48d9a30030c505f8adea9ebbd8d01f03ad4edbed3057302e83ab37c9feecf6fb284a09c2739db332c9a0a50e3308ed02cbcc9df3666b6e2a4af3e30fed9d950f64bd3ffa5b6858938baf101b37f32351107d034b8aa0aa0b56c1a10c23a2071a1c555045c8f8fccb7774453f5b6ce9873f3eb3799cc2951cd427690789ea5874100c4842d426a74cd4a864b56da7f484d8e7272504a696f6df3a294dfc0ba8107ec08e0|23bac334e461c3edb4c3e6e77118a682|9ae124ad7d58142dc5f5eca3b92800a8571cdc990d37deb0aab417ba97639cd43db33987c08f9e7804144d5066d785dc849086efc664ad2875e00c63773927ed|3','-----BEGIN PUBLIC KEY-----\nMIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAnsb3Be4d75rspBRlE19K\nly1nfjyM59L1Im3AVxwYUxfBazgUaXj/C/5yIi7WPjPZcop58lFUK8vBSjRpKetL\naRSaP4NqeXGpNa7ZH+jskz8o/ZhyR0rvt0IVdx49+Maym9j2n765oMei2XxRySLk\nDkMJ2V365+cqOvTGCx/F4Sz3YT8eeLLAGfx8x2kXckgX88Gh2MQRW39k7nXnAAik\np8UFqOSUBY8i6tJrXApqyAPqGPjMn8hfu9tQnT9qTTI0Y6tqNDIC9S355Dn0p61m\nQfp1Dzjdus5lmn9l5txEEayjF9ywucjTOd9MxPEoxnuR6xbCxFyEHEvIe0fnxi95\ntQIDAQAB\n-----END PUBLIC KEY-----\n',2,0,'3|$argon2id$v=19$m=65536,t=4,p=1$SzFxT1NBZmRwVklZc0EwQg$YhdaaN2DhZb8AeoCiOnZm2kK/RFzPevFpln32/Tpj7M');
INSERT INTO `oc_authtoken` VALUES (3,'bob','bob','ig0ciVecu+3tIcM6V8ruXG/xxhM5AiW0+yuCIOrbRQTGoyXvck+lBzX6iip3HvQ9mL+JL/gumwThfeYhLlv22tYmlxK1A3l5/Ar+tzzefw6OPSl5uad6fNvzTlk2qrLonGEBZIrmuVF1031hSVvijO2keo2xv6fnoE6hsDNbU0ImZrl2TA97fCXFhYCW+LxauQ3jap/HrAy1cXGW188vYld4FpSS/a7BFDYjQIiRWRM+RUOmr0DfaND8PWumQztvZrBCt1U0Yf06tE0AKajXaMEESpCXSIMckUT1nfW4+kAQFsZ8ZAONM/8vb1QfA/zEo5SkztoMUY2qgxPtjQV7iA==','Thunderbird','246e6f21e01796faca5c49a23c64c4327139d3ad9dfc097042f183ca967caddd13156cc3e65662d49af12127b71158deb80dc1b7fd3703d7843703d60a4359e4',1,0,1796914555,1796914555,NULL,NULL,'b65753bb31af14359cbbafddf3a9062e68b266d39a2d838fa54ba69bebe1da24be67bf88d376f9d18242455e1ad390779d41dd08bae724d318a08ef34dd27d4b025f7dba8728a7f04cff958e98afc1561c672db4806561209c8f096d12e426513d5740ea39755c01574c9e29a73de5c0eac30a54bc9ce503a2b43fb97d1cb2d062ea44e0854d5e89dd94e2a0c531d367693e7527bae8f06afeb961d742546f27082b12a78a21a253a1ac59987dd9cdf3f9db8fae0dc4ee7e8872e480eced9c532c0645b075b6411c3b1691927dc1f68d8bdb01bd879c2906006e3f3c99b377c499021e00a28a6be72feec2cd0f54a8b817b8994d06c8b4892b608e5c940618bfc799e628ad5adda1e654c3627a8ff82b5cf3f0f0cc5f40ae19289f5cab20b3225eed8ddb04318814e2e98bebd3f2a60ef671260d3227a736292d2ed0afdf903f00b45d72a002d5a902d0bd27e87bd9564052bb8be80184c7428b0b2497e20604a4f8ceecd889063fc6550893549d6f564bc342fc0dd74adff0105c86c4d2aa30938876c37b362e60b8aa2ac9ad51cbde28d750e434926dd1cbfc3350c7f611a236a2382e9d40bfa7161d51699d9f42326825339217b6bc411840cf67956002f26d63c54ed10eaf3374be81b356c239d6327ed5b503c2344ce80037df2a4884b8cbcf5ab3d6dd63e7d219183bb73086cfcc3b1d58bfa20c5aba9759a714a4a6f6d05837020441132a35bfece244855e56acfb1f1f731655ad0de391d4b10f6263bc3c470b795f96d1f8aeccaa308f04e83a67e2ef9ab5e83e74531e2a2048b7f98156f83482235cffbfaf5ebe436cfd8dda0d60b4a1889087bfce035966b639228d62c74361b1d5f924e5d7550802aa88003b6bdbd56304733e3f56e290577e44c86144638df1b87794e82d3019ca16b792ca95b36d4bd708cca3f6dfc875e68b314e2ad5413cb3df008a748517f0f29c6a5c1ed59e2582706fdf49a5b7bcdfbd17c3a8fb5ceeab96838943082f5b656c9f4ed6c766f77aea2367e91d8d6dca35a92f0ff57ab421a6ddb3ae50f69693add95109ca1e5b94c563aabeb71519e3eb9c8f90e52fc9d9222e7b1f1a08a6fc52a5543e93e1ba70b4d6ab5b3dfa88de15185869a31d802c89ac4f495d82980002b6873008df14abaed3c1684752cb87a61f8e5730c13f9bf615c1ac7f94b08ade24e7fd302ac9ec45cce280372406d87b82cdd378cf808c8a7655a881067fbba3201470265996c12be8c5649edbb61a86055a99b87dde75acc5c3ff902ff695b7fce7e18f82c12354b624b5d2227fdbf6a020ca2b1c5f1b71ecb3e75a0d0a9b985f2e3f637dbb37adbfd5c1ab664965e6f7434e56a2dbd71d245aee5c46e2a113bc359c5e83d573eb69d8cfde3fae589b5ff08f113fd9a25a0ba0907ec7c8abf589d4bb6f96ef1d79961f68ebd909ea8dc8ce487e2cfeb8238e1c26a2596bc0168221841788d3338b153011b265ed4c9a4cbdc1019136b8522191d31ea35e832b5e842e37410dee8e7429167de08ec324fd2b0f71177ce99db9bedc433494d4f52c026a6d96bc02bcae2ac817901a5f3482185ab766965bd0bdbf59bca18a1f31aebf84b45bfe769f7b2b22774a4db9fa93bc00a5b1a15e98a06bbe2f423ce6e74fb43f3e53c34f1539e3e0576acbc70e491528b35f864d44061e5a00d760c06c475ab6ffd0d0ee1f718ac0daad185a1879ace5a525ae81b19e44e8dccf9b7b2d5ded2f129ebebbbfea31204c843e068ffa3a247ffe4a3ea1544778911de1870bbf969826958e363edcd15da7fe4c428f21a54e56ae2b9b00d18bd576bc027450e061f636f1f4a72aeaea408d6db457c5cc76e92be3b8c8b1f5f99ab7becbd72c0c135c8a6bef24caf57e86a89cfb28a3188365ce02c8e0a2813bd8cd4e06b6536d8c2aa87f140a5f6d23c8063854269e1e0ef0b365aed275b2d64369c058eb01f83e544cb7c4c7d9c366e7f657c3e4b7df7ca8ca0f838a638e1f23bf416d4a711b4d3894fd90635f6b9f5f355d6a2103d36beac1f2439aad0030ffcea0986f8497db072da89b619929a9cb6102ebfeac23183dc23684927d5433d7a249bc7c549e37f0002a0a35e3f5ab8efc7b1698f41d41ae353a9bae0f76d5813df9ff785c28805be5ba3e18131f9a5c15397eb48a601d6b12e094f0bf58a1787d70e3a37275c92a81c31de82773286e532c865374f6b4724d2ab13643b4ee4eb0db476ff89ca28fced721fa90ad0a17c1c0f1d6397175890c3c80ab29fbb8f5df16db39009d9a16fc07655c9fb150dfbeafd87ac60df21dffc3d4252dcba2da5ced8a1ca63280dde6cc327ccd8f04ac4d174cbc37769324437081fc8681f30ae6511a7c3ce6631c87e86e99312f43bcd41bd0bea43ca335d12a28010088dfbd094949145a|57f47fff0103d44e1ee49eaee6bb74b4|b76a388440d9d9fb663d4e002f54a988d5dc8ea968567fab92cce0a30eea97764397b9e2c47a4c8bb2634d8705a51533eb2e5601f5f604583572ab41a9a07fbb|3','-----BEGIN PUBLIC KEY-----\nMIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAxGAGii1sEpbYxDlp9dkq\nRAm4sDyzr/lfsLn1Bx9JpEFOCHuZFYnxvclq2cb8CGiTe7PAMIMXUDJiZoIQwgNh\nmMlFqiD7N9YXHJZxsFPFjhzSWcDg2GT52EiD7KNedPVE5nIWb4+oz2eA3ekTa2Mw\nXHDpMe3LwLpiik5rQgiI1JoMiGKObfUsba1Y+DVIkyLzKeqwlkb9oyrKi3IYp1/P\noiL1RdkqZNmrr9ZZ9y4jIXlLRhh+dAdV/2vvxJd/2uKqWaMIfVjNI2EsvSaoxR7P\nwQlN+QqAbNZvDfsAMphJRPC9dpIqL0WhHWcw8L/8iLoL8QvhROX9kXNrDjv0DrqA\naQIDAQAB\n-----END PUBLIC KEY-----\n',2,0,'3|$argon2id$v=19$m=65536,t=4,p=1$TFowZDhYWU45SVo0RW1QUA$TvI0RCXXq+5JY+IcQsgewxjMVTcF/nZqvOSCmNZRbQk');
/*!40000 ALTER TABLE `oc_authtoken` ENABLE KEYS */;
UNLOCK TABLES;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;


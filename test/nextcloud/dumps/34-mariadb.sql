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
INSERT INTO `oc_users` VALUES ('admin',NULL,'3|$argon2id$v=19$m=65536,t=4,p=1$Y2xsYU54MHUxMGluV0w4QQ$RkgHAAolqL6NWlsBwdTF3cmT/Xoe85/wZc5FQqEhKb4','admin');
INSERT INTO `oc_users` VALUES ('alice','Alice','3|$argon2id$v=19$m=65536,t=4,p=1$Yk1TOFRwdU9wRTJnU0cuaQ$09oIxL58PJGxdtLNY6R7rXmnOWJ+4zjTk+c1puGf9V8','alice');
INSERT INTO `oc_users` VALUES ('bob','Bob','3|$argon2id$v=19$m=65536,t=4,p=1$NENNVnIxOWdncWkzTUxhRw$/1c18X97BzDDrwfOMwKtEGfktERau74Z6Yiws/fkZBk','bob');
INSERT INTO `oc_users` VALUES ('carol','Carol','3|$argon2id$v=19$m=65536,t=4,p=1$Si9DWGpzQnhxeFUvdGZLdA$02BqYQhyYDl9vgGBzeEj+tmSwJ6RhmwQQYQr2x0Qzoc','carol');
INSERT INTO `oc_users` VALUES ('dave','Dave','3|$argon2id$v=19$m=65536,t=4,p=1$R1NXTlhiOUdVb3ZkLko3WQ$YfJJ4PDsIbqtRTyTtnhjj6xnIfgCvilT7ksO4Nc1TPw','dave');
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
INSERT INTO `oc_preferences` VALUES ('admin','circles','userSingleId','fEyZhnnrnP412LkdpxpGYxM8dYSEmzv',0,1,2,'fEyZhnnrnP412LkdpxpGYxM8dYSEmzv');
INSERT INTO `oc_preferences` VALUES ('admin','core','templateDirectory','Templates/',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('admin','files_sharing','user_needs_share_refresh','0',0,4,0,'');
INSERT INTO `oc_preferences` VALUES ('admin','firstrunwizard','apphint','19',0,2,0,'');
INSERT INTO `oc_preferences` VALUES ('admin','login','firstLogin','1796914536',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('admin','login','lastLogin','1796914536',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('admin','password_policy','failedLoginAttempts','0',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('alice','activity','configured','yes',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('alice','avatar','generated','true',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('alice','avatar','version','1',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('alice','circles','userSingleId','46QGdIMqZEpLiyQWby9AyAXOZBY1klM',0,1,2,'46QGdIMqZEpLiyQWby9AyAXOZBY1klM');
INSERT INTO `oc_preferences` VALUES ('alice','core','templateDirectory','Templates/',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('alice','files_sharing','user_needs_share_refresh','0',0,4,0,'');
INSERT INTO `oc_preferences` VALUES ('alice','login','firstLogin','1796914564',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('alice','login','lastLogin','1796914564',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('alice','password_policy','failedLoginAttempts','0',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('alice','settings','email','alice@example.org',0,1,2,'alice@example.org');
INSERT INTO `oc_preferences` VALUES ('bob','activity','configured','yes',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('bob','avatar','generated','true',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('bob','avatar','version','1',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('bob','circles','userSingleId','Uq98NYyHpiVKxSMz4V5W5bZcAUnLIZN',0,1,2,'Uq98NYyHpiVKxSMz4V5W5bZcAUnLIZN');
INSERT INTO `oc_preferences` VALUES ('bob','core','templateDirectory','Templates/',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('bob','files_sharing','user_needs_share_refresh','0',0,4,0,'');
INSERT INTO `oc_preferences` VALUES ('bob','login','firstLogin','1796914565',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('bob','login','lastLogin','1796914565',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('bob','password_policy','failedLoginAttempts','0',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('bob','settings','email','bob@example.org',0,1,2,'bob@example.org');
INSERT INTO `oc_preferences` VALUES ('carol','activity','configured','yes',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('carol','avatar','generated','true',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('carol','avatar','version','1',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('carol','circles','userSingleId','wSaCLyTyjoXbrONpvO4bKVcduhW2CSX',0,1,2,'wSaCLyTyjoXbrONpvO4bKVcduhW2CSX');
INSERT INTO `oc_preferences` VALUES ('carol','core','templateDirectory','Templates/',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('carol','files_sharing','user_needs_share_refresh','0',0,4,0,'');
INSERT INTO `oc_preferences` VALUES ('carol','login','firstLogin','1796914569',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('carol','login','lastLogin','1796914569',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('carol','password_policy','failedLoginAttempts','0',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('carol','settings','email','carol@example.org',0,1,2,'carol@example.org');
INSERT INTO `oc_preferences` VALUES ('dave','avatar','generated','true',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('dave','avatar','version','1',0,0,0,'');
INSERT INTO `oc_preferences` VALUES ('dave','circles','userSingleId','wNXaXFwcf8ivaguDXQkI6j3XF8cn7mr',0,1,2,'wNXaXFwcf8ivaguDXQkI6j3XF8cn7mr');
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
INSERT INTO `oc_calendars` VALUES (10,'principals/users/alice','Scratch','scratch',2,NULL,0,'#999999',NULL,'VEVENT',0,1796914568,NULL,NULL);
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
INSERT INTO `oc_calendarobjects` VALUES (1,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//Sabre//Sabre VObject 4.5.6//EN\r\nCALSCALE:GREGORIAN\r\nBEGIN:VEVENT\r\nUID:aem7yKprakK5Y9MgdvEU2zgSvXhyoPma\r\nDTSTAMP:20261210T145536Z\r\nSUMMARY:Example event - open me!\r\nDTSTART:20261217T100000Z\r\nDTEND:20261217T110000Z\r\nDESCRIPTION:Welcome to Nextcloud Calendar!\\n\\nThis is a sample event - expl\r\n ore the flexibility of planning with Nextcloud Calendar by making any edit\r\n s you want!\\n\\nWith Nextcloud Calendar\\, you can:\\n- Create\\, edit\\, and m\r\n anage events effortlessly.\\n- Create multiple calendars and share them wit\r\n h teammates\\, friends\\, or family.\\n- Check availability and display your \r\n busy times to others.\\n- Seamlessly integrate with apps and devices via Ca\r\n lDAV.\\n- Customize your experience: schedule recurring events\\, adjust not\r\n ifications and other settings.\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','aem7yKprakK5Y9MgdvEU2zgSvXhyoPma.ics',1,1796914536,'5cc1042089b39504ef665790ee2a4cc5',853,'VEVENT',1797501600,1797505200,'aem7yKprakK5Y9MgdvEU2zgSvXhyoPma',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (3,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//Sabre//Sabre VObject 4.5.6//EN\r\nCALSCALE:GREGORIAN\r\nBEGIN:VEVENT\r\nUID:Y1qcoslP2gBKAwrzG2AiL3mhDBBdjepx\r\nDTSTAMP:20261210T145604Z\r\nSUMMARY:Example event - open me!\r\nDTSTART:20261217T100000Z\r\nDTEND:20261217T110000Z\r\nDESCRIPTION:Welcome to Nextcloud Calendar!\\n\\nThis is a sample event - expl\r\n ore the flexibility of planning with Nextcloud Calendar by making any edit\r\n s you want!\\n\\nWith Nextcloud Calendar\\, you can:\\n- Create\\, edit\\, and m\r\n anage events effortlessly.\\n- Create multiple calendars and share them wit\r\n h teammates\\, friends\\, or family.\\n- Check availability and display your \r\n busy times to others.\\n- Seamlessly integrate with apps and devices via Ca\r\n lDAV.\\n- Customize your experience: schedule recurring events\\, adjust not\r\n ifications and other settings.\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','Y1qcoslP2gBKAwrzG2AiL3mhDBBdjepx.ics',4,1796914564,'496148986f55c7aa0924676da5a8b8b6',853,'VEVENT',1797501600,1797505200,'Y1qcoslP2gBKAwrzG2AiL3mhDBBdjepx',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (4,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//Sabre//Sabre VObject 4.5.6//EN\r\nCALSCALE:GREGORIAN\r\nBEGIN:VEVENT\r\nUID:nn3MH0WNJiUZNXkinloOJSFC2ET3YOJs\r\nDTSTAMP:20261210T145605Z\r\nSUMMARY:Example event - open me!\r\nDTSTART:20261217T100000Z\r\nDTEND:20261217T110000Z\r\nDESCRIPTION:Welcome to Nextcloud Calendar!\\n\\nThis is a sample event - expl\r\n ore the flexibility of planning with Nextcloud Calendar by making any edit\r\n s you want!\\n\\nWith Nextcloud Calendar\\, you can:\\n- Create\\, edit\\, and m\r\n anage events effortlessly.\\n- Create multiple calendars and share them wit\r\n h teammates\\, friends\\, or family.\\n- Check availability and display your \r\n busy times to others.\\n- Seamlessly integrate with apps and devices via Ca\r\n lDAV.\\n- Customize your experience: schedule recurring events\\, adjust not\r\n ifications and other settings.\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','nn3MH0WNJiUZNXkinloOJSFC2ET3YOJs.ics',8,1796914565,'add66b5ebf0d83b6e40bba923c35e870',853,'VEVENT',1797501600,1797505200,'nn3MH0WNJiUZNXkinloOJSFC2ET3YOJs',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (5,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//nextcloud fixture//EN\r\nBEGIN:VEVENT\r\nUID:standup\r\nDTSTAMP:20260101T000000Z\r\nSUMMARY:Standup\r\nDTSTART:20260302T080000Z\r\nDTEND:20260302T083000Z\r\nRRULE:FREQ=WEEKLY;COUNT=6\r\nEXDATE:20260309T080000Z\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','standup.ics',4,1796914566,'51b4333b3e8836da14da904588d8b086',262,'VEVENT',1772438400,1775464200,'standup',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (6,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//nextcloud fixture//EN\r\nBEGIN:VEVENT\r\nUID:holiday\r\nDTSTAMP:20260101T000000Z\r\nSUMMARY:Summer holiday\r\nDTSTART;VALUE=DATE:20260801\r\nDTEND;VALUE=DATE:20260815\r\nTRANSP:TRANSPARENT\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','holiday.ics',4,1796914566,'4689a5b7309028e7a8cc480a47b3fbd5',243,'VEVENT',1785542400,1786752000,'holiday',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (7,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//nextcloud fixture//EN\r\nBEGIN:VEVENT\r\nUID:dentist\r\nDTSTAMP:20260101T000000Z\r\nSUMMARY:Dentist\r\nDTSTART:20260210T090000Z\r\nDTEND:20260210T094500Z\r\nCLASS:PRIVATE\r\nSTATUS:TENTATIVE\r\nLOCATION:Main street 4\\, Prague\r\nORGANIZER:mailto:alice@example.org\r\nATTENDEE;CN=Outside;PARTSTAT=ACCEPTED;SCHEDULE-STATUS=3.7:mailto:outside@ex\r\n ample.net\r\nBEGIN:VALARM\r\nACTION:DISPLAY\r\nDESCRIPTION:reminder\r\nTRIGGER:-PT15M\r\nEND:VALARM\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','dentist.ics',4,1796914566,'bf89e34eb730f8645d32ddd1d220a212',481,'VEVENT',1770714000,1770716700,'dentist',1,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (8,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//nextcloud fixture//EN\r\nBEGIN:VEVENT\r\nUID:besprechung\r\nDTSTAMP:20260101T000000Z\r\nSUMMARY:Besprechung Café ü\r\nDTSTART:20260415T100000Z\r\nDTEND:20260415T110000Z\r\nDESCRIPTION:Line one\\nLine two\\, with a comma\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','besprechung.ics',4,1796914567,'f6923a43b512650ecfa9f410fb75f7e0',274,'VEVENT',1776247200,1776250800,'besprechung',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (9,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//nextcloud fixture//EN\r\nBEGIN:VTODO\r\nUID:buy-milk\r\nDTSTAMP:20260101T000000Z\r\nSUMMARY:Buy milk\r\nDUE:20260320T120000Z\r\nSTATUS:NEEDS-ACTION\r\nPRIORITY:5\r\nEND:VTODO\r\nEND:VCALENDAR\r\n','buy-milk.ics',5,1796914567,'472e8170e76289b215d15b58aa0c314b',215,'VTODO',0,0,'buy-milk',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (10,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//nextcloud fixture//EN\r\nBEGIN:VEVENT\r\nUID:planning-1\r\nDTSTAMP:20260101T000000Z\r\nSUMMARY:Planning 1\r\nDTSTART:20260501T130000Z\r\nDTEND:20260501T140000Z\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','planning-1.ics',6,1796914567,'c733110befd615f36290135183ff6369',216,'VEVENT',1777640400,1777644000,'planning-1',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (11,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//nextcloud fixture//EN\r\nBEGIN:VEVENT\r\nUID:planning-2\r\nDTSTAMP:20260101T000000Z\r\nSUMMARY:Planning 2\r\nDTSTART:20260502T130000Z\r\nDTEND:20260502T140000Z\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','planning-2.ics',6,1796914567,'f4e873144a56dcbddf38beba380e5c1f',216,'VEVENT',1777726800,1777730400,'planning-2',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (12,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//nextcloud fixture//EN\r\nBEGIN:VEVENT\r\nUID:planning-3\r\nDTSTAMP:20260101T000000Z\r\nSUMMARY:Planning 3\r\nDTSTART:20260503T130000Z\r\nDTEND:20260503T140000Z\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','planning-3.ics',6,1796914567,'d042df491932fcaa01d8e7dd04a3c0f1',216,'VEVENT',1777813200,1777816800,'planning-3',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (13,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//nextcloud fixture//EN\r\nBEGIN:VEVENT\r\nUID:old-1\r\nDTSTAMP:20260101T000000Z\r\nSUMMARY:Alter Termin 1\r\nDTSTART:20240301T100000Z\r\nDTEND:20240301T110000Z\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','old-1.ics',7,1796914567,'5676fe9377b4a3d4620d945243ee9dfa',215,'VEVENT',1709287200,1709290800,'old-1',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (14,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//nextcloud fixture//EN\r\nBEGIN:VEVENT\r\nUID:old-2\r\nDTSTAMP:20260101T000000Z\r\nSUMMARY:Alter Termin 2\r\nDTSTART:20240302T100000Z\r\nDTEND:20240302T110000Z\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','old-2.ics',7,1796914567,'2d0648e4413aba7b44964550b0a3a340',215,'VEVENT',1709373600,1709377200,'old-2',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (15,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//nextcloud fixture//EN\r\nBEGIN:VEVENT\r\nUID:kickoff-1\r\nDTSTAMP:20260101T000000Z\r\nSUMMARY:Project step 1\r\nDTSTART:20260601T100000Z\r\nDTEND:20260601T110000Z\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','kickoff-1.ics',9,1796914567,'1572640afc12b3e282cb37a3c83493f6',219,'VEVENT',1780308000,1780311600,'kickoff-1',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (16,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//nextcloud fixture//EN\r\nBEGIN:VEVENT\r\nUID:kickoff-2\r\nDTSTAMP:20260101T000000Z\r\nSUMMARY:Project step 2\r\nDTSTART:20260602T100000Z\r\nDTEND:20260602T110000Z\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','kickoff-2.ics',9,1796914568,'0bcbdd5a2eff252123a8872936949902',219,'VEVENT',1780394400,1780398000,'kickoff-2',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (17,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//nextcloud fixture//EN\r\nBEGIN:VEVENT\r\nUID:cancelled\r\nDTSTAMP:20260101T000000Z\r\nSUMMARY:Cancelled trip\r\nDTSTART:20260601T080000Z\r\nDTEND:20260601T180000Z\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','cancelled-deleted.ics',4,1796914568,'664d2cf50f9966cfb82c63e06aac73a7',219,'VEVENT',1780300800,1780336800,'cancelled',0,0,1796914568);
INSERT INTO `oc_calendarobjects` VALUES (18,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//nextcloud fixture//EN\r\nBEGIN:VEVENT\r\nUID:scratch-1\r\nDTSTAMP:20260101T000000Z\r\nSUMMARY:Scratch event\r\nDTSTART:20260701T080000Z\r\nDTEND:20260701T090000Z\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','scratch-1.ics',10,1796914568,'4afde23642fa2a21aea6aa89e258b5bb',218,'VEVENT',1782892800,1782896400,'scratch-1',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (19,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//Sabre//Sabre VObject 4.5.6//EN\r\nCALSCALE:GREGORIAN\r\nBEGIN:VEVENT\r\nUID:jLHDIKSTNGOVAas8j9PiZVQQ5v4gk8tx\r\nDTSTAMP:20261210T145609Z\r\nSUMMARY:Example event - open me!\r\nDTSTART:20261217T100000Z\r\nDTEND:20261217T110000Z\r\nDESCRIPTION:Welcome to Nextcloud Calendar!\\n\\nThis is a sample event - expl\r\n ore the flexibility of planning with Nextcloud Calendar by making any edit\r\n s you want!\\n\\nWith Nextcloud Calendar\\, you can:\\n- Create\\, edit\\, and m\r\n anage events effortlessly.\\n- Create multiple calendars and share them wit\r\n h teammates\\, friends\\, or family.\\n- Check availability and display your \r\n busy times to others.\\n- Seamlessly integrate with apps and devices via Ca\r\n lDAV.\\n- Customize your experience: schedule recurring events\\, adjust not\r\n ifications and other settings.\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','jLHDIKSTNGOVAas8j9PiZVQQ5v4gk8tx.ics',11,1796914569,'bede004d4b4fb8c343c52171437c24d2',853,'VEVENT',1797501600,1797505200,'jLHDIKSTNGOVAas8j9PiZVQQ5v4gk8tx',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (20,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nCALSCALE:GREGORIAN\r\nPRODID:-//IDN nextcloud.com//Birthday calendar//EN\r\nBEGIN:VEVENT\r\nDTSTAMP:20261210T145610Z\r\nDTSTART;VALUE=DATE:19850514\r\nDTEND;VALUE=DATE:19850515\r\nUID:card-alice-contacts-004\r\nRRULE:FREQ=YEARLY\r\nSUMMARY:🎂 Contact004 Example (1985)\r\nTRANSP:TRANSPARENT\r\nX-NEXTCLOUD-BC-FIELD-TYPE:BDAY\r\nX-NEXTCLOUD-BC-UNKNOWN-YEAR:0\r\nX-NEXTCLOUD-BC-YEAR:1985\r\nBEGIN:VALARM\r\nTRIGGER;VALUE=DURATION:PT9H\r\nACTION:DISPLAY\r\nDESCRIPTION:🎂 Contact004 Example (1985)\r\nEND:VALARM\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','contacts-card-004.vcf.ics',12,1796914570,'8885c1bba9dae4054f1e668a3fdd9d94',537,'VEVENT',484876800,2145916800,'card-alice-contacts-004',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (21,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nCALSCALE:GREGORIAN\r\nPRODID:-//IDN nextcloud.com//Birthday calendar//EN\r\nBEGIN:VEVENT\r\nDTSTAMP:20261210T145611Z\r\nDTSTART;VALUE=DATE:19850918\r\nDTEND;VALUE=DATE:19850919\r\nUID:card-alice-contacts-008\r\nRRULE:FREQ=YEARLY\r\nSUMMARY:🎂 Contact008 Example (1985)\r\nTRANSP:TRANSPARENT\r\nX-NEXTCLOUD-BC-FIELD-TYPE:BDAY\r\nX-NEXTCLOUD-BC-UNKNOWN-YEAR:0\r\nX-NEXTCLOUD-BC-YEAR:1985\r\nBEGIN:VALARM\r\nTRIGGER;VALUE=DURATION:PT9H\r\nACTION:DISPLAY\r\nDESCRIPTION:🎂 Contact008 Example (1985)\r\nEND:VALARM\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','contacts-card-008.vcf.ics',12,1796914571,'f2e1d782615088d267c8d25cbd3030f4',537,'VEVENT',495849600,2145916800,'card-alice-contacts-008',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (22,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nCALSCALE:GREGORIAN\r\nPRODID:-//IDN nextcloud.com//Birthday calendar//EN\r\nBEGIN:VEVENT\r\nDTSTAMP:20261210T145611Z\r\nDTSTART;VALUE=DATE:19850413\r\nDTEND;VALUE=DATE:19850414\r\nUID:card-alice-contacts-012\r\nRRULE:FREQ=YEARLY\r\nSUMMARY:🎂 Contact012 Example (1985)\r\nTRANSP:TRANSPARENT\r\nX-NEXTCLOUD-BC-FIELD-TYPE:BDAY\r\nX-NEXTCLOUD-BC-UNKNOWN-YEAR:0\r\nX-NEXTCLOUD-BC-YEAR:1985\r\nBEGIN:VALARM\r\nTRIGGER;VALUE=DURATION:PT9H\r\nACTION:DISPLAY\r\nDESCRIPTION:🎂 Contact012 Example (1985)\r\nEND:VALARM\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','contacts-card-012.vcf.ics',12,1796914571,'6553315cb2fac6447d628c56eb7703da',537,'VEVENT',482198400,2145916800,'card-alice-contacts-012',0,0,NULL);
INSERT INTO `oc_calendarobjects` VALUES (23,'BEGIN:VCALENDAR\r\nVERSION:2.0\r\nCALSCALE:GREGORIAN\r\nPRODID:-//IDN nextcloud.com//Birthday calendar//EN\r\nBEGIN:VEVENT\r\nDTSTAMP:20261210T145612Z\r\nDTSTART;VALUE=DATE:19850514\r\nDTEND;VALUE=DATE:19850515\r\nUID:card-alice-friends-004\r\nRRULE:FREQ=YEARLY\r\nSUMMARY:🎂 Contact004 Example (1985)\r\nTRANSP:TRANSPARENT\r\nX-NEXTCLOUD-BC-FIELD-TYPE:BDAY\r\nX-NEXTCLOUD-BC-UNKNOWN-YEAR:0\r\nX-NEXTCLOUD-BC-YEAR:1985\r\nBEGIN:VALARM\r\nTRIGGER;VALUE=DURATION:PT9H\r\nACTION:DISPLAY\r\nDESCRIPTION:🎂 Contact004 Example (1985)\r\nEND:VALARM\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n','friends-card-004.vcf.ics',12,1796914572,'39bd45e59063795b4d69bd48288e9283',536,'VEVENT',484876800,2145916800,'card-alice-friends-004',0,0,NULL);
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
INSERT INTO `oc_calendarchanges` VALUES (1,'aem7yKprakK5Y9MgdvEU2zgSvXhyoPma.ics',1,1,1,0,1796914536);
INSERT INTO `oc_calendarchanges` VALUES (2,'contacts-default.ics',1,2,1,0,1796914536);
INSERT INTO `oc_calendarchanges` VALUES (3,'contacts-default.ics',2,2,3,0,1796914560);
INSERT INTO `oc_calendarchanges` VALUES (4,'Y1qcoslP2gBKAwrzG2AiL3mhDBBdjepx.ics',1,4,1,0,1796914564);
INSERT INTO `oc_calendarchanges` VALUES (5,'nn3MH0WNJiUZNXkinloOJSFC2ET3YOJs.ics',1,8,1,0,1796914565);
INSERT INTO `oc_calendarchanges` VALUES (6,'standup.ics',2,4,1,0,1796914566);
INSERT INTO `oc_calendarchanges` VALUES (7,'holiday.ics',3,4,1,0,1796914566);
INSERT INTO `oc_calendarchanges` VALUES (8,'dentist.ics',4,4,1,0,1796914566);
INSERT INTO `oc_calendarchanges` VALUES (9,'besprechung.ics',5,4,1,0,1796914567);
INSERT INTO `oc_calendarchanges` VALUES (10,'buy-milk.ics',1,5,1,0,1796914567);
INSERT INTO `oc_calendarchanges` VALUES (11,'planning-1.ics',1,6,1,0,1796914567);
INSERT INTO `oc_calendarchanges` VALUES (12,'planning-2.ics',2,6,1,0,1796914567);
INSERT INTO `oc_calendarchanges` VALUES (13,'planning-3.ics',3,6,1,0,1796914567);
INSERT INTO `oc_calendarchanges` VALUES (14,'old-1.ics',1,7,1,0,1796914567);
INSERT INTO `oc_calendarchanges` VALUES (15,'old-2.ics',2,7,1,0,1796914567);
INSERT INTO `oc_calendarchanges` VALUES (16,'kickoff-1.ics',1,9,1,0,1796914567);
INSERT INTO `oc_calendarchanges` VALUES (17,'kickoff-2.ics',2,9,1,0,1796914568);
INSERT INTO `oc_calendarchanges` VALUES (18,'cancelled.ics',6,4,1,0,1796914568);
INSERT INTO `oc_calendarchanges` VALUES (19,'cancelled.ics',7,4,3,0,1796914568);
INSERT INTO `oc_calendarchanges` VALUES (20,'scratch-1.ics',1,10,1,0,1796914568);
INSERT INTO `oc_calendarchanges` VALUES (21,'jLHDIKSTNGOVAas8j9PiZVQQ5v4gk8tx.ics',1,11,1,0,1796914569);
INSERT INTO `oc_calendarchanges` VALUES (22,'contacts-card-004.vcf.ics',1,12,1,0,1796914570);
INSERT INTO `oc_calendarchanges` VALUES (23,'contacts-card-008.vcf.ics',2,12,1,0,1796914571);
INSERT INTO `oc_calendarchanges` VALUES (24,'contacts-card-012.vcf.ics',3,12,1,0,1796914571);
INSERT INTO `oc_calendarchanges` VALUES (25,'friends-card-004.vcf.ics',4,12,1,0,1796914572);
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
INSERT INTO `oc_calendarsubscriptions` VALUES (1,'holidays','principals/users/alice','Holidays',NULL,0,NULL,NULL,NULL,NULL,1796914569,1,'https://calendar.invalid/holidays.ics');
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
INSERT INTO `oc_dav_shares` VALUES (5,'principals/users/alice','calendar',4,7,'ZnaG22xJcYSrDXtc',NULL);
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
INSERT INTO `oc_cards` VALUES (2,1,'BEGIN:VCARD\r\nVERSION:3.0\r\nPRODID:-//Sabre//Sabre VObject 4.5.6//EN\r\nUID:alice\r\nFN;X-NC-SCOPE=v2-federated:Alice\r\nN;X-NC-SCOPE=v2-federated:Alice;;;;\r\nEMAIL;TYPE=OTHER;X-NC-SCOPE=v2-federated:alice@example.org\r\nPHOTO;ENCODING=b;TYPE=image/png;0=v2-federated:iVBORw0KGgoAAAANSUhEUgAAAgAA\r\n AAIACAYAAAD0eNT6AAAACXBIWXMAAA7EAAAOxAGVKw4bAAAeWUlEQVR4nO3d13Jc19mg4Q+JBM\r\n GcMyVRDGICZStYtqtmTufkP59Lm4uYS5iqqTmQGZSIwCyJFIlIAiBAgMjdPQeyflv6CQkke60O\r\n 63mObNnV3y6xCLy9915rdczNLNYCAChKZ6MvAADITwAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAA\r\n AUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAU\r\n SAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSA\r\n AAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAA\r\n QIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQI\r\n EEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEE\r\n AAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAA\r\n AUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAU\r\n SAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSA\r\n AAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAA\r\n QIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQI\r\n EEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEE\r\n AAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUSAAAQIEEAAAUqLvRFwDUx+z0Yvzv//V1ss\r\n //7/9xPs72H072+UBeAgDaxOC1pzE1Pp/s87/5f48FALQRjwCgDdRqEUPXR5LOeHx/KuZmlpLO\r\n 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\r\n M+qYm1l0eDUAFMYdAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgA\r\n IJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJ\r\n AAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAA\r\n AokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAo\r\n kAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokA\r\n AAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAA\r\n gAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgA\r\n IJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJ\r\n AAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAA\r\n AokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAo\r\n kAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokA\r\n AAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAA\r\n gAIJAAAokAAAgAIJAAAokAAAgAIJAAAokAAAgAIJAAAo0P8HFE6tH6Gt6sIAAAAASUVORK5CYI\r\n I=\r\nX-SOCIALPROFILE;TYPE=NEXTCLOUD;X-NC-SCOPE=v2-published:http://localhost:180\r\n 91/u/alice\r\nCLOUD:alice@http://localhost:18091\r\nEND:VCARD\r\n','Database:alice.vcf',1796914561,'165976b9ada1b720397f3af04dfe2d27',11286,'alice');
INSERT INTO `oc_cards` VALUES (3,1,'BEGIN:VCARD\r\nVERSION:3.0\r\nPRODID:-//Sabre//Sabre VObject 4.5.6//EN\r\nUID:bob\r\nFN;X-NC-SCOPE=v2-federated:Bob\r\nN;X-NC-SCOPE=v2-federated:Bob;;;;\r\nEMAIL;TYPE=OTHER;X-NC-SCOPE=v2-federated:bob@example.org\r\nPHOTO;ENCODING=b;TYPE=image/png;0=v2-federated:iVBORw0KGgoAAAANSUhEUgAAAgAA\r\n AAIACAYAAAD0eNT6AAAACXBIWXMAAA7EAAAOxAGVKw4bAAAbJ0lEQVR4nO3d+Y/c933f8ffM7H\r\n 2fPHZ5UxRFyaRkWbJsyanl201txa6RpgfQogWK/tZ/p0BRoGnRoEjjtHBsxI7jJJalxLJkSbZO\r\n iiLF+1juknufc/UHtQIc2Iotaz7fmf08HgAhiRbwegug6Kdmd75TWttcbgYAkJVy0QcAAOkJAA\r\n DIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADI\r\n kAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkA\r\n AAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAA\r\n gAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgA\r\n wJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJ\r\n AADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAA\r\n DIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADI\r\n kAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkA\r\n AAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAA\r\n gAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgA\r\n wJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJ\r\n AADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAADIkAAAgAwJAA\r\n DIkAAAgAwJAADIUFfRB0ARVjYW4+lXv130GcmUSuUolSJKUY5SqRTlUjkqla4olypRqXRFpVyJ\r\n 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\r\n itHByeiqdBd9GhACAPgVyqVyVMpdUS5XolLpikqpEpVKJSrlrqiUK9Hb3R/9PYPR3zsUAz2D0d\r\n 87+P/+ejAGeoc8ihfaXGltc7lZ9BEAQFrlog8AANITAACQIQEAABkSAACQIQEAABkSAACQIQEA\r\n ABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAAB\r\n kSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkS\r\n AACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAA\r\n CQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQ\r\n IQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQ\r\n EAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEA\r\n ABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAAB\r\n kSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkS\r\n AACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAA\r\n CQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQ\r\n IQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQ\r\n EAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABkSAACQIQEAABn6v/ofu+cx\r\n jP3RAAAAAElFTkSuQmCC\r\nX-SOCIALPROFILE;TYPE=NEXTCLOUD;X-NC-SCOPE=v2-published:http://localhost:180\r\n 91/u/bob\r\nCLOUD:bob@http://localhost:18091\r\nEND:VCARD\r\n','Database:bob.vcf',1796914562,'74968fd57e31092727758d10b9f93b92',10137,'bob');
INSERT INTO `oc_cards` VALUES (4,1,'BEGIN:VCARD\r\nVERSION:3.0\r\nPRODID:-//Sabre//Sabre VObject 4.5.6//EN\r\nUID:carol\r\nFN;X-NC-SCOPE=v2-federated:Carol\r\nN;X-NC-SCOPE=v2-federated:Carol;;;;\r\nEMAIL;TYPE=OTHER;X-NC-SCOPE=v2-federated:carol@example.org\r\nPHOTO;ENCODING=b;TYPE=image/png;0=v2-federated:iVBORw0KGgoAAAANSUhEUgAAAgAA\r\n AAIACAYAAAD0eNT6AAAACXBIWXMAAA7EAAAOxAGVKw4bAAAeLElEQVR4nO3dd7Cl91nY8ee029\r\n vu3XJ3V9vUVr2iGoxlkJHtgDHEYMUF24lDQlzowU7IACEJMziZiQMh4xAgGHAsbCMcS2BkQIqL\r\n bMuWrLbqV9v77u1767nn5A9JRuOobLn7vve8v89nRrMae6TnGY/vPd/ze8973tLB8dlmAABJKe\r\n e9AACQPQEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkS\r\n AACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAA\r\n CQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQ\r\n IAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIA\r\n EAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEA\r\n AAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAA\r\n kSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkS\r\n AACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAA\r\n CQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQ\r\n IAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIA\r\n EAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEA\r\n AAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAAkSAACQIAEAAA\r\n kSAACQoGreCwDLW73RjNHpeowcX4ix6YUYma4/9+fxhRidrsfUXD3m682YX2zEwmIz5uvP/7nY\r\n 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\r\n AEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAE\r\n iQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQ\r\n AACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAA\r\n CABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACA\r\n BAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABA\r\n kAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkA\r\n AEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAE\r\n iQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQ\r\n AACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAA\r\n CABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACA\r\n BAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABA\r\n kAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABAkAAEiQAACABP0/Mnt4GHCINnkA\r\n AAAASUVORK5CYII=\r\nX-SOCIALPROFILE;TYPE=NEXTCLOUD;X-NC-SCOPE=v2-published:http://localhost:180\r\n 91/u/carol\r\nCLOUD:carol@http://localhost:18091\r\nEND:VCARD\r\n','Database:carol.vcf',1796914562,'4808e933f0426c8e3338231011003d5f',11223,'carol');
INSERT INTO `oc_cards` VALUES (6,3,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-alice-contacts-001\r\nFN:Contact001 Example\r\nN:Example;Contact001;;;\r\nEMAIL;TYPE=WORK:c001@example.org\r\nTEL;TYPE=CELL:+4930000001\r\nEND:VCARD\r\n','card-001.vcf',1796914570,'604054d8b9f6a8bfc5bcc39cef63ecf2',175,'card-alice-contacts-001');
INSERT INTO `oc_cards` VALUES (7,3,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-alice-contacts-002\r\nFN:Contact002 Example\r\nN:Example;Contact002;;;\r\nEMAIL;TYPE=WORK:c002@example.org\r\nTEL;TYPE=CELL:+4930000002\r\nEND:VCARD\r\n','card-002.vcf',1796914570,'3eaa33b60061d13261573da5516b4545',175,'card-alice-contacts-002');
INSERT INTO `oc_cards` VALUES (8,3,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-alice-contacts-003\r\nFN:Contact003 Example\r\nN:Example;Contact003;;;\r\nEMAIL;TYPE=WORK:c003@example.org\r\nTEL;TYPE=CELL:+4930000003\r\nEND:VCARD\r\n','card-003.vcf',1796914570,'e8b56c00c963a6ea6f48ef1f9460f663',175,'card-alice-contacts-003');
INSERT INTO `oc_cards` VALUES (9,3,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-alice-contacts-004\r\nFN:Contact004 Example\r\nN:Example;Contact004;;;\r\nEMAIL;TYPE=WORK:c004@example.org\r\nTEL;TYPE=CELL:+4930000004\r\nBDAY:1985-05-14\r\nORG:Example 004;Sales\r\nNOTE:Met at the fair\\, 2025\\nCall back\r\nEND:VCARD\r\n','card-004.vcf',1796914570,'397615515f1a155778f355e2ce13bbce',255,'card-alice-contacts-004');
INSERT INTO `oc_cards` VALUES (10,3,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-alice-contacts-005\r\nFN:Zoë Ünal005 Example\r\nN:Example;Zoë Ünal005;;;\r\nEMAIL;TYPE=WORK:c005@example.org\r\nTEL;TYPE=CELL:+4930000005\r\nEND:VCARD\r\n','card-005.vcf',1796914570,'b0c12e30e70d824156dfffc3d1dbdd40',181,'card-alice-contacts-005');
INSERT INTO `oc_cards` VALUES (11,3,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-alice-contacts-006\r\nFN:Contact006 Example\r\nN:Example;Contact006;;;\r\nEMAIL;TYPE=WORK:c006@example.org\r\nTEL;TYPE=CELL:+4930000006\r\nEND:VCARD\r\n','card-006.vcf',1796914570,'30d56ac4e246484f247779c45422e7a5',175,'card-alice-contacts-006');
INSERT INTO `oc_cards` VALUES (12,3,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-alice-contacts-007\r\nFN:Contact007 Example\r\nN:Example;Contact007;;;\r\nEMAIL;TYPE=WORK:c007@example.org\r\nTEL;TYPE=CELL:+4930000007\r\nEND:VCARD\r\n','card-007.vcf',1796914571,'3de1bc5ee9d5f9e5824ee1eabaf87a9e',175,'card-alice-contacts-007');
INSERT INTO `oc_cards` VALUES (13,3,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-alice-contacts-008\r\nFN:Contact008 Example\r\nN:Example;Contact008;;;\r\nEMAIL;TYPE=WORK:c008@example.org\r\nTEL;TYPE=CELL:+4930000008\r\nBDAY:1985-09-18\r\nORG:Example 008;Sales\r\nNOTE:Met at the fair\\, 2025\\nCall back\r\nEND:VCARD\r\n','card-008.vcf',1796914571,'98429aa8b20dcf69018518cdd95b606c',255,'card-alice-contacts-008');
INSERT INTO `oc_cards` VALUES (14,3,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-alice-contacts-009\r\nFN:Contact009 Example\r\nN:Example;Contact009;;;\r\nEMAIL;TYPE=WORK:c009@example.org\r\nTEL;TYPE=CELL:+4930000009\r\nEND:VCARD\r\n','card-009.vcf',1796914571,'fe819b570920544c002771fc3fe62095',175,'card-alice-contacts-009');
INSERT INTO `oc_cards` VALUES (15,3,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-alice-contacts-010\r\nFN:Zoë Ünal010 Example\r\nN:Example;Zoë Ünal010;;;\r\nEMAIL;TYPE=WORK:c010@example.org\r\nTEL;TYPE=CELL:+4930000010\r\nEND:VCARD\r\n','card-010.vcf',1796914571,'2d7bde9ecfb8aba8031cf0563721dc02',181,'card-alice-contacts-010');
INSERT INTO `oc_cards` VALUES (16,3,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-alice-contacts-011\r\nFN:Contact011 Example\r\nN:Example;Contact011;;;\r\nEMAIL;TYPE=WORK:c011@example.org\r\nTEL;TYPE=CELL:+4930000011\r\nEND:VCARD\r\n','card-011.vcf',1796914571,'fc1b67e6d7907f8290e09838b5989dd4',175,'card-alice-contacts-011');
INSERT INTO `oc_cards` VALUES (17,3,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-alice-contacts-012\r\nFN:Contact012 Example\r\nN:Example;Contact012;;;\r\nEMAIL;TYPE=WORK:c012@example.org\r\nTEL;TYPE=CELL:+4930000012\r\nBDAY:1985-04-13\r\nORG:Example 012;Sales\r\nNOTE:Met at the fair\\, 2025\\nCall back\r\nEND:VCARD\r\n','card-012.vcf',1796914571,'f036c538d70d0aaca5a15a0ed74f993b',255,'card-alice-contacts-012');
INSERT INTO `oc_cards` VALUES (18,6,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-alice-friends-001\r\nFN:Contact001 Example\r\nN:Example;Contact001;;;\r\nEMAIL;TYPE=WORK:c001@example.org\r\nTEL;TYPE=CELL:+4930000001\r\nEND:VCARD\r\n','card-001.vcf',1796914571,'3bcd8d397b695d2369c52dd017d2bb4c',174,'card-alice-friends-001');
INSERT INTO `oc_cards` VALUES (19,6,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-alice-friends-002\r\nFN:Contact002 Example\r\nN:Example;Contact002;;;\r\nEMAIL;TYPE=WORK:c002@example.org\r\nTEL;TYPE=CELL:+4930000002\r\nEND:VCARD\r\n','card-002.vcf',1796914572,'707c0c81abbc5e2277974393c42db5db',174,'card-alice-friends-002');
INSERT INTO `oc_cards` VALUES (20,6,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-alice-friends-003\r\nFN:Contact003 Example\r\nN:Example;Contact003;;;\r\nEMAIL;TYPE=WORK:c003@example.org\r\nTEL;TYPE=CELL:+4930000003\r\nEND:VCARD\r\n','card-003.vcf',1796914572,'ebb36d6378468035973a3d099e5734eb',174,'card-alice-friends-003');
INSERT INTO `oc_cards` VALUES (21,6,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-alice-friends-004\r\nFN:Contact004 Example\r\nN:Example;Contact004;;;\r\nEMAIL;TYPE=WORK:c004@example.org\r\nTEL;TYPE=CELL:+4930000004\r\nBDAY:1985-05-14\r\nORG:Example 004;Sales\r\nNOTE:Met at the fair\\, 2025\\nCall back\r\nEND:VCARD\r\n','card-004.vcf',1796914572,'bf201d5b7d1f31a816bedc4ae31bb0ff',254,'card-alice-friends-004');
INSERT INTO `oc_cards` VALUES (22,6,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-alice-friends-005\r\nFN:Zoë Ünal005 Example\r\nN:Example;Zoë Ünal005;;;\r\nEMAIL;TYPE=WORK:c005@example.org\r\nTEL;TYPE=CELL:+4930000005\r\nEND:VCARD\r\n','card-005.vcf',1796914572,'fe8bf7f4064bd941704082e39a19dbad',180,'card-alice-friends-005');
INSERT INTO `oc_cards` VALUES (23,4,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-bob-contacts-001\r\nFN:Contact001 Example\r\nN:Example;Contact001;;;\r\nEMAIL;TYPE=WORK:c001@example.org\r\nTEL;TYPE=CELL:+4930000001\r\nEND:VCARD\r\n','card-001.vcf',1796914572,'d515da70de083d2369045e7f72299db3',173,'card-bob-contacts-001');
INSERT INTO `oc_cards` VALUES (24,4,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-bob-contacts-002\r\nFN:Contact002 Example\r\nN:Example;Contact002;;;\r\nEMAIL;TYPE=WORK:c002@example.org\r\nTEL;TYPE=CELL:+4930000002\r\nEND:VCARD\r\n','card-002.vcf',1796914572,'4414ff3c57d0dcacf0cfaa52d6389d1e',173,'card-bob-contacts-002');
INSERT INTO `oc_cards` VALUES (25,4,'BEGIN:VCARD\r\nVERSION:3.0\r\nUID:card-bob-contacts-003\r\nFN:Contact003 Example\r\nN:Example;Contact003;;;\r\nEMAIL;TYPE=WORK:c003@example.org\r\nTEL;TYPE=CELL:+4930000003\r\nEND:VCARD\r\n','card-003.vcf',1796914572,'d2d2bf08b2a17f2f0d604c534b446bc6',173,'card-bob-contacts-003');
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
INSERT INTO `oc_cards_properties` VALUES (25,1,2,'X-SOCIALPROFILE','http://localhost:18091/u/alice',0);
INSERT INTO `oc_cards_properties` VALUES (26,1,2,'CLOUD','alice@http://localhost:18091',0);
INSERT INTO `oc_cards_properties` VALUES (37,1,3,'UID','bob',0);
INSERT INTO `oc_cards_properties` VALUES (38,1,3,'FN','Bob',0);
INSERT INTO `oc_cards_properties` VALUES (39,1,3,'N','Bob;;;;',0);
INSERT INTO `oc_cards_properties` VALUES (40,1,3,'EMAIL','bob@example.org',0);
INSERT INTO `oc_cards_properties` VALUES (41,1,3,'X-SOCIALPROFILE','http://localhost:18091/u/bob',0);
INSERT INTO `oc_cards_properties` VALUES (42,1,3,'CLOUD','bob@http://localhost:18091',0);
INSERT INTO `oc_cards_properties` VALUES (53,1,4,'UID','carol',0);
INSERT INTO `oc_cards_properties` VALUES (54,1,4,'FN','Carol',0);
INSERT INTO `oc_cards_properties` VALUES (55,1,4,'N','Carol;;;;',0);
INSERT INTO `oc_cards_properties` VALUES (56,1,4,'EMAIL','carol@example.org',0);
INSERT INTO `oc_cards_properties` VALUES (57,1,4,'X-SOCIALPROFILE','http://localhost:18091/u/carol',0);
INSERT INTO `oc_cards_properties` VALUES (58,1,4,'CLOUD','carol@http://localhost:18091',0);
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
INSERT INTO `oc_addressbookchanges` VALUES (1,'default',1,2,1,1796914536);
INSERT INTO `oc_addressbookchanges` VALUES (2,'default',2,2,3,1796914560);
INSERT INTO `oc_addressbookchanges` VALUES (3,'Database:alice.vcf',1,1,1,1796914561);
INSERT INTO `oc_addressbookchanges` VALUES (4,'Database:alice.vcf',2,1,2,1796914561);
INSERT INTO `oc_addressbookchanges` VALUES (5,'Database:alice.vcf',3,1,2,1796914561);
INSERT INTO `oc_addressbookchanges` VALUES (6,'Database:bob.vcf',4,1,1,1796914561);
INSERT INTO `oc_addressbookchanges` VALUES (7,'Database:bob.vcf',5,1,2,1796914562);
INSERT INTO `oc_addressbookchanges` VALUES (8,'Database:bob.vcf',6,1,2,1796914562);
INSERT INTO `oc_addressbookchanges` VALUES (9,'Database:carol.vcf',7,1,1,1796914562);
INSERT INTO `oc_addressbookchanges` VALUES (10,'Database:carol.vcf',8,1,2,1796914562);
INSERT INTO `oc_addressbookchanges` VALUES (11,'Database:carol.vcf',9,1,2,1796914562);
INSERT INTO `oc_addressbookchanges` VALUES (12,'Database:dave.vcf',10,1,1,1796914563);
INSERT INTO `oc_addressbookchanges` VALUES (13,'Database:dave.vcf',11,1,2,1796914563);
INSERT INTO `oc_addressbookchanges` VALUES (14,'Database:dave.vcf',12,1,2,1796914563);
INSERT INTO `oc_addressbookchanges` VALUES (15,'Database:dave.vcf',13,1,3,1796914564);
INSERT INTO `oc_addressbookchanges` VALUES (16,'card-001.vcf',1,3,1,1796914570);
INSERT INTO `oc_addressbookchanges` VALUES (17,'card-002.vcf',2,3,1,1796914570);
INSERT INTO `oc_addressbookchanges` VALUES (18,'card-003.vcf',3,3,1,1796914570);
INSERT INTO `oc_addressbookchanges` VALUES (19,'card-004.vcf',4,3,1,1796914570);
INSERT INTO `oc_addressbookchanges` VALUES (20,'card-005.vcf',5,3,1,1796914570);
INSERT INTO `oc_addressbookchanges` VALUES (21,'card-006.vcf',6,3,1,1796914570);
INSERT INTO `oc_addressbookchanges` VALUES (22,'card-007.vcf',7,3,1,1796914571);
INSERT INTO `oc_addressbookchanges` VALUES (23,'card-008.vcf',8,3,1,1796914571);
INSERT INTO `oc_addressbookchanges` VALUES (24,'card-009.vcf',9,3,1,1796914571);
INSERT INTO `oc_addressbookchanges` VALUES (25,'card-010.vcf',10,3,1,1796914571);
INSERT INTO `oc_addressbookchanges` VALUES (26,'card-011.vcf',11,3,1,1796914571);
INSERT INTO `oc_addressbookchanges` VALUES (27,'card-012.vcf',12,3,1,1796914571);
INSERT INTO `oc_addressbookchanges` VALUES (28,'card-001.vcf',1,6,1,1796914571);
INSERT INTO `oc_addressbookchanges` VALUES (29,'card-002.vcf',2,6,1,1796914572);
INSERT INTO `oc_addressbookchanges` VALUES (30,'card-003.vcf',3,6,1,1796914572);
INSERT INTO `oc_addressbookchanges` VALUES (31,'card-004.vcf',4,6,1,1796914572);
INSERT INTO `oc_addressbookchanges` VALUES (32,'card-005.vcf',5,6,1,1796914572);
INSERT INTO `oc_addressbookchanges` VALUES (33,'card-001.vcf',1,4,1,1796914572);
INSERT INTO `oc_addressbookchanges` VALUES (34,'card-002.vcf',2,4,1,1796914572);
INSERT INTO `oc_addressbookchanges` VALUES (35,'card-003.vcf',3,4,1,1796914572);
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
INSERT INTO `oc_authtoken` VALUES (1,'alice','alice','lGfe+KsZ3/rcNByl4Gl5TAL74GJDV65Hxw/iPIENRwJDfZgwlgeIrrI2272iM6i5rrGd3QnzauazVdMM8KvpBe/oolB0S9gjsMJBZSkg7wUNAekCIwUalGt5+VqI0tW2t+/GWqL3Xr9FYx2NdwNfxHLyZNy8tLJZEfpmfLx4h5wLVgBzPuIqS+OZcJbmCAOMfA1UzlkHNSn7HPwTMP/WvLjxwtX/So97oVTy42Tk8I2IIWqjZyp0ufgd9A/NqQZfUMeNu694U/JfKiEVBjHp+cOy3vjgIEsKTuHW9LdG8H9oDmpURy4I67b3N27AD4CWI7D8y/0wUGyOX2ZTUPo1wA==','Phone One','c13e7502400c05986d0ca98b890a3330b8d9df4bcdb993d7323be933c7192a3f357a3d7011f8fa9568d064d0aa67d9c0394ba471ba9f517b1aac60267a5aad0e',1,0,1796914573,1796914573,NULL,NULL,'4825ad53b7247670b6057590040cc0be71806d9658f66991d7876febef6583327bfdfc42bf34bf81e5af101cc60e5caa05b6400fd7b9ae8d46479b5bde209c1e590e146d27944ac957ba3d0ba0ce81071140e8b0992a6a4d8a2265ddbace603c8170027315edcff86b8951cc296f9ae8da3038dd3e6f307bd82ba8b96bd7cd73aa59c7b331230d17e85ed193c84eb69154d5f6bd5e4d2ea982153fdd1e9c7aec8f87a5da15d6d599264e807b1f568b5bf02076eef3e7b28c01f1f0e4229c641ccaffbf4e6e86bd6bb500d18cf257d5fce7d861e13f6ce0544c498e9868c698ea27b350be789f9d5b084fa4cea5782b0d4ac2f667d0aa53d9e396ce3d535c5e623e00763731daa028245c1b451ba6b494ca2e889c34886e9d2ce907135ffff15fb0476ab7229b435d821ac557b0df1c6c6f37e9b9801f20bc1e6aa5391b9d29f768fad64c0379f65cd5bbfc0817d56d1fa033671cd9811d80b86aa52b1271954a3594a47e0a5ab00861299724b2e2aaf03680d832600959b7cf391209d888a421dde3fbef2f03e47a5f5fc47460007077f7e8ef93d16c0e30d060b3158b0b84455fc6d42c163da0dbf52116591ca9abebb77d308b3461b3d8ef85da08e9ea364c629d781523bef448fd957d34a5b17096e602b628ed0a5b814b6618d5692bb24d81f501444090bd170c6a1cfa0c302dc007219be05e6574ada9522957d75bc7d88505637d6b90a8906e35d6c4d8bc078e19913a390191f2f0c96852f272de781aeb9ef3ced9376e0dfc29482610f34dfc4bd98fcf8c451632347e514897e92b74165e83b30dab512bc76ffbe4ae9a8cf36f90e09e9d18e9d3f88b9cff684cb0fb137a22474e4cbf9d60fce12bc575d7cb36e872715235a993ad37572c170f450b368113624776437d5491e48d6e7d13d8cceb98144f4f46e1f91b13daf07e4057811ceb161df06bbb4b93b8fc7cd82f249cc73b2b7378a019e11df0d4c50438a6f5345c5a618f9af4e2b0cbb7fd98f66dcf871ac188df76c16ed0f118d44ab885d41d8dccd0e387d985d26c729819cd7e3e1052fdea20430f5edb0df3b134e50bab63087902df5023087e9cdd1c7c3d2a987d02f4752458bc94576002562ce4bd7b7a2d74141ab21bb829f2499a37866529d380b239a147314c3662145ce73e1c031db631c7e3657e69165d28304d7a7fe742932c2ac006f548eaf5dc0b97d02847ecad0b01253d06cb058d9915ed1669966b75a34a7ed13b4d5e54af2e8e56562fc04c70aa3949b5b70347259efcc3790a4daf95955106c147fc5e23f01e1d452166d58989b6f713f4c082947e407fb1b44a342e4750682fdc68c7a72ef570f961676181fb8510fa0289195c157045d13c8d2b7a78667beb24cb5dc1ee79d6f1933136db5d048b020c1e90727f7b025f572a9c7fdfa4b86930d6f2b83aaae8b33171e10bd9f4cf40021d2cae83fc7071b02b1bb1dbc4949184dc3aba48a6d992c8144b9dd6544d50989c8612e3e864b9c6a3230c3f539d30947c79ae921fb277237d77ea61d5ad55a781af1590d799a17c46c3cf884171ea0e19e41ddeb8d1b45167ff22018382c9e313ebad4c995556e44559597ff822b27aae0b82a127151edb43bf808957365d9c9af46aa5c16bb41ea1a1e5686d57b3160783a74b5ba0c3b55192caeadff1014d92bd911581459932486c93968f4e76d2283d89a21e4bd566b7c9044747600ba0b325ddf3d9de13c5c0e730beb96dd35b54a882d998b987345611d43d6f8c130da36705328993e12b5e63d73fd44d91f61a8ca6ff124fd08924b719fbd99ee7b9af10027aa88352c2ed1ca732e2c21a1f3cf303a2bed7d4f7b806f7e5caa103bbaada7d6c1fe18a5ae409b04378d85ffa71245a8eafd015e5faff881ad89e7f05565c551607c2f461bf451cdee16244b6c4dc19dc5e54c6382586a518ad286ec1b68894d32d98ac789645e838dc020d77d513ea2b46d1a2e43c0c490c3095a7ff053d07edd84359ff0cd0e9897468446ab2c8c9c386759a7b33179d453b9fba184b1a2a83e35ad9b2d4b57f59cdcc1643a6b5bcfd332ff85454897a4c7e5a80b37fd3b5730a7f9cc7d9bade91143f7cea94f90b6b4a5dc251189eef62780d44c21306f59f0b8bed1dc56293855caa3e32c71eae92d2fd3d804aa2b003de424363da62b719f347827b65341953fb12bf2edb69f27a9549fcf1843d0f2dbba495dee84234721e9180c96a9b2d37c7543fe2ca64cee700300acdc47f83fce60e37c3d0bbc2d006a0a83cbe583e0cb8c529724b3e1d390c1944bcad8ddba955f352681313383d8e19719a7b54406c528a424a199d7770a30c15af3b4fc8a82a658fe821e00868d0417ba9298bfd4e0d13e1d8c73d41c70ff451d4d0448f4843e80bb35f73c5609504bd|7869608aa178674421b1145d3ab8942f|dbb9e0a940416d46472a1e892f75484f42a616b13d4e55bcd9377cb8d899b38b31eb6586ec5fba5e55b1a0e6f52586b420a8c6e9db9b7b7b3c9fb23aec2c2adf|3','-----BEGIN PUBLIC KEY-----\nMIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAqQSYdfX8RQd5qcC6KlDg\n6R4w2iSWJHxpfZgChCv5SibP9Esc+/UsVvAEkQhkeJeuvWhtoLgLo1xdbdo/Vv6l\nugZcDmX7pkB2ru80dN+9Cg08igxnqVBmZr8fZiSXyRMd/PVOxsBdAeVDJYbLaS6K\nrOc7o0KzTmj6qESucm7oUAa7wn9RwqiRUTkgejcA+zTTWt08EUY6tPp0MzYhAaa2\nZ62dO2Ir1gA7R+gmEOmzLIhhAxi2XhV/l/UZ++u9cHbKIINXyLdCwOC+tzHB8RpJ\ni14GiVu5whlPtyMufhhaB9Eaq+zBjRoJznJRFyB7872USIo7l0AvC0emYTqkWnuF\nTwIDAQAB\n-----END PUBLIC KEY-----\n',2,0,'3|$argon2id$v=19$m=65536,t=4,p=1$Z210UUdxUnJTVDdxbGxZdw$coJPQq7DGbl8MJH0m+Wn4m6lCWmGQPIYbqk/lmjvWtw');
INSERT INTO `oc_authtoken` VALUES (2,'alice','alice','rols7mEVsJKRJ3W5OG16CkvrSewxSkcZzVWinJBlKI0SQj7FvHlOOncYfueQUS6rWsoD/5v1TWMTcvq7lpAh8+Kfw1CloGxhe44Pw+1CT5DDnSKzjzVPVwOuI718PtKiIqSCmEnhfaWfgURyFUrkwFNIIxrt4f8jMd83O7tdAEn07/Vp5MnI9SWXY+xZVQwJpI8PWLiVLyeOr+VF0wgUUkvQbA2VJ0AHKPhibGnBB/Zjvn0iA8sI8jwPLj1Uy6pT9d6MtezkYZZL8XAoiCGGmSW3c19fbrwoMg/Pxr6nI1KM8hrEsp/LsBKdj6Lph/FaKZZendzWzzw8vjF9GFU/Cw==','DAVx5 on Pixel','f637b4cf4c85070e732bd892583de4671862af743ef3b10bbb99a1eda6c5abfc1a09c6342c49bcbd659bccbf625298e2c7a2a48b80450dcfd16af5919e207548',1,0,1796914573,1796914573,NULL,NULL,'d7c2f8e4d4fd31eb2484a7385041f04533a74e3abf307f110ee523623084edc44b9a2ae329ca399f5569a0072da45a43045d7b6f52375550de054844dc39455f792863db50a40208049a4ad1baad2066c75acf8671554fb913e09b30503afdf69147cd33b53acf0ee2a477b319250f2a22ff60f89fa033ffbcf6e21e25e33a143b55efbf33c504ded07df6d9ceb530ab9c6fee18a72deab7eb78a7dd421ccc0a2ebab96ac4d66992b99a96e4496c867699469ea231dd038d9e8b0afa48c29834cd79a3bb8d554193f9ebf1e27e14b117424be368d8aa6cc156371532502bfaf72095f6bda69a80d476fb8195d1b437e396715c6b7a70c611e62c77c8c05bad4065147fcb1d8925e5101a51fcbf2f732b6acf8634962d998b6aba4d32dce6a89703d1625313e42778609424a106d5a4970b92ae8debfe63e05ba4a818c1b6b5a42d02864fcbb25a2a5041c2e24d4c545c11763b3939dac36baace34b90b868b978ee73ea8e10f666c344c7448a6a2477c77f7e4b0700b63c87872d6b9896085d423f4655b8539684010bd6f50c7452c7666a76c4db710f56715cde52b6f30eaacfd092ff71902d57771ae70be4beaeae4636605321c616a61705093f995a5396e248c39930dc2c09474a082c1877eba44a125052318cab085fc00636eb3d6010a16cf1a9250a6f5d5efbd027b7dfd2cc0d944d44d80b9153e154d1aa6750a7fa6238685735caa1be210e2324fca78dca6e5ffe2a8bd42eb81b26cb145d70c80a505aa3c4e64de05bfab60a76a3c00757cdc0f42b97fe7f464eedd79c734994cd4d325332703434e7b083c68ee78116f94b36c4c5fabc4e7ac7a924089b28b77a08ecca38d15719cc866036b283264c0d96f9c7fcf65662c44da54c03caa1c65ec39882227b2ac51ea0a0b0100a8808ebd0c867ce828ecc9d916fe3d46463eed5fe5c4203e6c5378fae50469d629d68c7fe045c067fcb5b95aebf52d24095c6d607a2a7848a810ac8926f07558c0833392141089ec9bae627de11dc94d43fb5061a3c0aae552d76798f8588a2f45613448047f342466a73c69c7eda7c381820f5255181dbae1c42b89aff8282c4b9cc591dc945e8b7093d34967394dd2a1fe5b86b37260a4d4870863f38c15b155ac09c228392c0c67830ff13a4367d90c720d554b914c9f41d259d3ca2bd8ef31dbfa0bc56a48bd4cdaf8ab7ff04afc24eaa413dc299fc7f977c6db0ad9c6f692452afed8f951bd77d689095ee654dfe341d4d81de881319ac416271f5ee73739a32a6ed1a6f763b5a7b7d1205be378e6965b5bc1613a05827c7e97b4b00a2d9e13846b13e99bf71b45f85372f1da4425afd6b4db5f4c4aded91f6893a68ffe8e0596bccf82b3f9cfda92178d144294468656dc594c13078574edca2e78e951cc89adf04f33b82ef6c6c81c75db4f814b3a8e4a71676bdc0becf49899903a3f9ae14fed768cd382f9e48a445f06f921e574165d5469e065f25daac337ab46e4f5a9e75a3bb85a3eed41b8cd03c13519021e7b6961ce81b57ff2897ba20658b89b23e77c9cee10d7f59b9f0545479b36f063f5c487d2121de05b1717a6aa1c8984435c2ebf1a64ef87845716ea4042e92b7b7d90cb42b71601085d07e9155e1fa6c95f9a00454b2ae75e2eaf6811e0161618dbcfde365e65f550de5a5dc7090d68e22058a869730313ef05e252a2ac45f0de6c3641f6049e14c0203ec9c9f0d78acc51da8e090fefd103c1811cfc1f6f5f9456c7184a25fa27cef6bd9b669adf3392417d16239775a6f78a0814a955a899801657a79d307d722d7745757f83c7008e45732465a57d4dcb5ccfa623ea567cfa3b644b9d78f2e2e74ca3082e90a68db859f668889d14c0d20f8e66e68c53ee2be57a2de7b4ecc62360100575a7e7c30dab3fe6058ef383025a018a565e7579897f9642b99c27c796ac50ffe8d106ce7adca851c6ac3d42b97091ac06a334b036c60b8f0aa1e65bc18ab72b25cca4f9669d8917b707aa9f934fe0c03cce8e24c173fb7dac1ffffd1cdaa777ea8945a34772cbb8389c081c3d80e5227e34b0306e12b33d4b3589082a8d2f16e3ec862daef8aa52831172dffe128edab29d355e8790ec03a4d5c46e334171451bcf6b15a36d7f7114c1b80413bdc48ba1e6c56008563530d5dab37654dac2b903c33fbb7066f977fa204626318052be032e951c3ed282b6ac5b0c5578087e58531e6e79b3dc094c1ade1a381bfc994acd968c90fb89dcc439b1b4d8c89e53047db6d5c850b10b8db1c836e806b14eb63b9dbcc2f3a67b493654aa12186a13d794633c9dae4314afefb98e2c9130d9e358ad38e6c7bc6aad04bfa34420050c31f65bc7828b510d9cbb9f09d45fa4496f9f696c2625bf59186c74db7eab5918f8a9c6510f706c93|af253aa0a797c640c7f4d8bf1e577f93|6cf73e13666c3fda34c3381cbd0b5f328a2d956b8a1b2a7baf10882456079e19549294927a54be170662685b7f7a790a370410ae57c725f90273d93996015008|3','-----BEGIN PUBLIC KEY-----\nMIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA1Gp5sRufvEAsz4Wpt7XN\n+Iy3fAnNFPBuK2V9HKtoXPW7RlrTr9mVk5aLiucs2EEtxcqTAWr1/+9QxwDcANQR\n0GXW8wuiix+E6lPmVpFVTG4LUKXFXjWaYJTidV7FjrcN8pDu4zg1fXDNEYrlGypq\noTerE6afOtjqEvnj4p12KH3sNf/Zzl4V3ht+TowRoC0/aQ/3A96jwEvqwRcWOigo\nn2hn/yOlLslJgok+iK7fINRk3FztJSrytygSRBU3x3GriHUj5LR1MBq+bf0Acv7B\n8F2tPDy3LPrlYdWrSg7fWkbkzBaM/kewYtb6VkasknxGSuMvLZmv0p99LC8cRgDg\nSwIDAQAB\n-----END PUBLIC KEY-----\n',2,0,'3|$argon2id$v=19$m=65536,t=4,p=1$Z210UUdxUnJTVDdxbGxZdw$coJPQq7DGbl8MJH0m+Wn4m6lCWmGQPIYbqk/lmjvWtw');
INSERT INTO `oc_authtoken` VALUES (3,'bob','bob','au6sa/gQ1/RpnvN6jxXwP8qM4U4CpG3S761giIax7PvL3SJ8I8ejGLV7qrXIymzWJ8J9HIeDxvHGl1AD+QUX14FKFaXmnyGZ5aFs5/IUFTklceKnhsHc7vNin862H798twrEgqZiDzbSY8BrlZoUd450vi5i6pQIM+LoSxYqezZC32N3uvzxKoc5wNLun7tPFAj3KOi0a8NLzdlm8uszoT3ot03i5SLcHAiisF6AgSPaHlYzMvN94Os7a6QIECCV/lmn5JDqn/3+jST6zY+MLsF3K9KTs1U6rYA85+WW4SnMdd66UwHWMGucpcIx3hQ8vCPAeiJbu/+HkN0FICzLiQ==','Thunderbird','890eb30dae2f077eed3695631481d53a58a74d4e67ff99637ca16dcecf65df2597ef571749b3925f6a3aa42229ed5e3e4c2830715ad69daac3cc44e27c4d0d31',1,0,1796914573,1796914573,NULL,NULL,'c1dc4cfadb5820f7b3a7faf930818f9743a89609eed96d622dd473354fc1afe08e079f7ae194f12cc886b7694a974a185a3113e1a88d5998464dc621684233f2f1f52612e3560a0d84c3fda71746ef3033f5558b4cf0e89cff78587cacf113608db0b9b4ae47fd431fc2e102e9104d6ec513cdb4059257612fe8d7b3cb821097db5d9521402e99b6825c2f00d924e1576a8bb5af084e453039a52248bfd398d1c1e8a6001029e9a84fc830ef33515cf92ccbd9fb757dbad42595397b16bc916c0480109656504b2018c963de67e3ba1e98face29b2f66e1b7140af5b898136a869f02d1302cfbf99340c8e6e842a20fae71f85a9ec110edd1a0ec19036c7f428e4f8ae2d7aa402a5e50e052e68970f68e3298310a4cabc6c81d912819b88113795a97d12cf37ad2f4b89df677431d6011b381e5c9bf81f39bfc74c456d80d67769c43074db3276f0c985303e1da596fb5e71446fbb6b80596958d8c15f7a9f4307c286af3448866396de8fe7fdfe0b4e70b5e8402e1ca1b2b3e78368ef75a93ff6260f93669c2b68df72644c0252740ec65a7e6c94ef30090eff62490865d4455ff1068fc1cdb8bb7118c585ac78f4411d3c1fcf77c1b16d38c413d821e78decf1d810509410ce5e4e9b09345f58402596e8f1be42a6f5b741fe23370e50f350352aa4bf2f9b82c5fb0382daeb877389378a47c97545c95cda795134e347abd94d8087beb56692c5a3c7d4f83761374e4506829ea9808e842eb16e4914d06151c4934b1dcd74a45396124c44c9fa2f5f5fa797f474757dfaafda7490bd2ad5b5f960dd3bbaab23cb2d3e8b8bf429b473de570f79061c8e6f1f30c9c689d784ab4b8dc9a4fe6c6e6516505df03276b356a2cbac7b6cd513c43fb0ee84723619fb64a17646a728f888b0070183a4694bb07bbaf2eeecdbda2b765cee10d9c247eee0b274d6a2c9ced63d951da121cc9aa2ab972c2ede278797db69dc32925a4f6686799658deeec15215e6b8594b8156b3b7497a4846ace34bae75ef7ae1b8b706b40e9b12c9ce05c98a5533a5a736150d4d2384a18dc8951e4db2f9a352ad3a88bfa1f290a2d198eb9a9ca4e9a3068905e2a84ad35047afa8b9cd12a85642b9cc413099e4408a03122dbcc9c87a3f068c9b2950f0a33fcc3a908d848dcbdf5f9d345ae7b244375c5dee28b54a2e885bf56f1449f67228ff2ba7d7e5743820deecf99d9ea2896dcbe567b88dbfa96569eb9adde571967664530bab179dc888e7ce2adac286629386db243c1d06950b982aa84bfa604cf0fcfe51c67e14f7169ea1e4d38f45971a8a2ae371dff942e410208be8adb411bf2eba4cd8fa6ff3cf32ab2f7f4f1e0655119149bb2b69280069541b80e673112e1422a2bd86c2128c2560738ff50d3e4ac917fdd14fcb85e3711d9c1efd3b61750ea35c686fab630748c205406866fac658046444587346161c94f666697828d204e5f14b78df96d2e569ea4216a0fd814b45b579accc90b7c2b79d505952a2b06a11fc997e3816d7f12528af509f6a880a0f24344a938099a63c1e5d12a4f397d342d532edff0d43ebc1ff5259d0e310e8999ea4f220c26be03af1d7856fcb7d095c6d5b1fd522d683c1a420d2c94b67898811714b0a06666201fa6fa4763d257c744d8a928770c4787bc754bc559b7a8ba5ff6acc757d499b0c01a7e3a7ce6914aba4168ea2ba2b88f5de0b41ae1042a6940ef92985aea559484ec6245052600721ed731123b91eb9fc9a281ee660db108f36058bcd2693d9b4e23c6b57ea98db67ec7548405fc3fc3e24ec7134ca839e94261f5a1b81d81534f818a61531eadcb05b80147f10b58d222dc85f232be4f46e065a7d9accabff09757bf87f381c2c050ddb23040ab4bbbd7daae38196d15b5a884f5176d835c0a5c301d8c0204f66316eb88161d91042f824b0d6444466ca801e9ad807d8b9a70e28aa87b5bb064d244b2910ecbff7448b63409c25f49cb4c8287e566316ca91ebd6f124faadcec8ad4372d90d03b86638ae497f5649aee8902f4b372998e9cabd5696464fa6eb5bdcac108f08c44e7fecdaf19ab6e126a4a3233fa441457a00d15693369f69a275e66273938c8bfb1e790282d5362e7a3fc2edd31b2283787737993f68b01b6a7d4079f1b5f336d5e346af338f95b7d331ffa93c0e13c95e1cb78c64fd1d555e38c1017c4030136eecb57c7178a81b2caf6d2a5c0daee797bf5e1eb8bb195cd277017415b605102617f9887190979b5675908c66273aa1dffc434ccff2f0409b7776299c9be963009bfca98ef7866505fc1cebd52edd0c6269899c4ed629844e6448cd7fdce4dc077c2363ddf92b068e95f6a0921158294eae0e6b0d140e2b70e0e4b6493631a941508c5b639010f72c154a5f0998fa84b7adb8|6f7f4d7aea88ef746d0a617543b4f15e|ecca67fa73cdbb733df4e5541e58ff843c482f492fa216d45de5c132882cf8632ba135a5ec33c07d5630a173f50a1ef3801cf9e95ccf79cfe9b185294fd68847|3','-----BEGIN PUBLIC KEY-----\nMIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA0rYrlqc1eMNeCV6Zk0Bs\nYyoXl6z/M6miIT5vE0EnxNgzqV6XwA4ZdnI3drKgA37Zw+EHC4GsXPzzanO91zGE\nHAom6/Msqi6vXffOdNwpPEor/8rpawoXTarC6VniBon970i4bdJUawWpobd58iB/\n3Y/m6cRHVrWEyaAN1yVgmqgjN9v+0X46pZ7JzBiCwkeavYGD341ZbMcP9c7xViOk\nUjsFlQuC5P4Fv7kIZigePWscg/yueqWEkK8K1AqNobBsFcOfdKNhFiHvrQa/ykHz\nmnqIO1I0a1h3s9GGs0ez1hrq7OVfy8owWCdBunqinFoeS3lZDmm1VPY8ITw0m6fL\n8QIDAQAB\n-----END PUBLIC KEY-----\n',2,0,'3|$argon2id$v=19$m=65536,t=4,p=1$bEVGbUlZTFdLVmlsOTVrUA$7bC601WKYo7+uR5/FqVI84dD7BWmplxcK6cucwoI3OE');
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


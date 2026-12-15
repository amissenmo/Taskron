-- MySQL dump 10.13  Distrib 8.0.46, for Linux (x86_64)
--
-- Host: localhost    Database: kronir_crm
-- ------------------------------------------------------
-- Server version	8.0.46-cll-lve

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

--
-- Table structure for table `agent_feedback`
--

DROP TABLE IF EXISTS `agent_feedback`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `agent_feedback` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `suggestion_id` bigint NOT NULL,
  `user_id` bigint DEFAULT NULL,
  `vote` smallint NOT NULL,
  `comment` mediumtext NOT NULL DEFAULT (_utf8mb4''),
  `knowledge_id` bigint DEFAULT NULL,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `suggestion_id` (`suggestion_id`,`user_id`),
  KEY `fk_agent_feedback_user_id` (`user_id`),
  KEY `fk_agent_feedback_knowledge_id` (`knowledge_id`),
  CONSTRAINT `fk_agent_feedback_knowledge_id` FOREIGN KEY (`knowledge_id`) REFERENCES `knowledge` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_agent_feedback_suggestion_id` FOREIGN KEY (`suggestion_id`) REFERENCES `agent_suggestions` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_agent_feedback_user_id` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE SET NULL,
  CONSTRAINT `agent_feedback_chk_1` CHECK ((`vote` in (-(1),1)))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `agent_feedback`
--

LOCK TABLES `agent_feedback` WRITE;
/*!40000 ALTER TABLE `agent_feedback` DISABLE KEYS */;
/*!40000 ALTER TABLE `agent_feedback` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `agent_suggestions`
--

DROP TABLE IF EXISTS `agent_suggestions`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `agent_suggestions` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `user_id` bigint DEFAULT NULL,
  `org_id` bigint DEFAULT NULL,
  `target_type` varchar(255) NOT NULL DEFAULT 'free',
  `target_id` bigint DEFAULT NULL,
  `query` mediumtext NOT NULL,
  `answer` mediumtext NOT NULL,
  `engine` varchar(255) NOT NULL DEFAULT 'db',
  `knowledge_ids` json NOT NULL DEFAULT (json_array()),
  `latency_ms` int NOT NULL DEFAULT '0',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `fk_agent_suggestions_user_id` (`user_id`),
  KEY `agent_suggestions_target` (`target_type`,`target_id`),
  KEY `agent_suggestions_created` (`created_at` DESC),
  CONSTRAINT `fk_agent_suggestions_user_id` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE SET NULL
) ENGINE=InnoDB AUTO_INCREMENT=3 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `agent_suggestions`
--

LOCK TABLES `agent_suggestions` WRITE;
/*!40000 ALTER TABLE `agent_suggestions` DISABLE KEYS */;
INSERT INTO `agent_suggestions` VALUES (1,1,2,'free',NULL,'سلام. در دانش ما چی میبینی؟\nسلام. در دانش ما چی میبینی؟','سلام. من «ایجنت راهکار» هستم. برای اینکه بتوانم به شما کمک کنم، لطفاً موضوع و شرح مسئله خود را در بخش‌های مربوطه وارد کنید. از آنجایی که در حال حاضر ورودی خاصی برای بررسی ندارید، ساختار پاسخ‌دهی من برای یک مورد فرضی (مثلاً «کندی در محیط تست») به شرح زیر خواهد بود:\n\n**خلاصه**\nدر این بخش، صورت‌مسئله شما به صورت فشرده بازنویسی می‌شود تا اطمینان حاصل کنیم که درک مشترکی از مشکل داریم.\n\n**تحلیل مسئله**\nدر اینجا ریشه‌های احتمالی مشکل (فنی، فرآیندی یا انسانی) بر اساس الگوهای رایج در پروژه‌های نرم‌افزاری بررسی می‌شود.\n\n**پیشنهادهای عملی**\n1. [تحلیل ریشه­ای] بررسی لاگ‌های سرور برای شناسایی گلوگاه‌های پردازشی.\n2. [راه حل عملی] بهینه‌سازی کوئری‌های دیتابیس که بیشترین زمان پاسخ‌دهی را دارند.\n3. [پیگیری و نظارت] تنظیم مانیتورینگ لحظه‌ای برای جلوگیری از تکرار وضعیت.\n4. [مستندسازی] ثبت تغییرات اعمال شده در «ویکی پروژه» جهت اطلاع سایر اعضای تیم.\n\n**سوابق و موارد مشابه**\nدر این بخش، به تجربیات مشابه در سامانه ارجاع داده می‌شود. (مثال: همکاران در مورد مشابه [۱] با تغییر تنظیمات کش، مشکل را در کمتر از ۲ ساعت حل کردند). اگر تجربه داخلی موجود نباشد، راهکارهای استاندارد صنعت نرم‌افزار ارائه خواهد شد.\n\n**اطلاعات دیگری از سیستم**\nدر اینجا جزئیات فنی مرتبط، مانند وضعیت فعلی سرورها، نسخه‌های مستقر (Deploy) یا محدودیت‌های دسترسی که ممکن است بر حل مسئله تأثیر بگذارد، ذکر می‌شود.\n\n**نتیجه­گیری**\nاین بخش شامل یک جمع‌بندی نهایی از مسیر پیش رو است. قدم بعدی شما برای شروع حل مسئله در این قسمت مشخص خواهد شد.\n\n---\n**منتظر دریافت جزئیات مسئله شما هستم تا بتوانم با تکیه بر دانش سامانه، راهکار اختصاصی ارائه دهم.**\n\n**نتیجه‌گیری**\nابتدا پیشنهادهای بالا را به ترتیب اجرا کنید و نتیجه را در همین تسک ثبت کنید تا برای همکاران بعدی به تجربه تبدیل شود.','gapgpt','[]',2233,'2026-12-14 06:13:07'),(2,1,2,'task',1,'جستجوی اسناد\n','**خلاصه**\nکاربر در جستجوی اسناد مرتبط با «توضیح تسک» و «معیار پذیرش» در چت‌بات با مشکل مواجه شده است؛ به نظر می‌رسد سیستم در بازیابی دقیق این مفاهیم کلیدی دچار نقص است.\n\n**تحلیل مسئله**\nمشکل احتمالاً ناشی از «کمبود کلمات کلیدی» (Keyword Sparsity) یا «عدم تطابق معنایی» (Semantic Mismatch) در ایندکس‌گذاری اسناد است. وقتی عبارات جستجو بسیار کوتاه هستند (مانند «توضیح» یا «عیار»)، موتور جستجو نتایج نویزدار یا نامرتبط برمی‌گرداند. همچنین ممکن است برچسب‌گذاری اسناد در پایگاه داده با عبارات کامل (توضیح تسک/معیار پذیرش) انجام شده باشد، اما جستجوگر تنها بخشی از عبارت را هدف قرار داده است.\n\n**پیشنهادهای عملی**\n1. [تحلیل ریشه­ای] بررسی لاگ‌های جستجو برای شناسایی عباراتی که منجر به «نتیجه صفر» شده‌اند تا کلمات کلیدی مترادف به اسناد اضافه شود.\n2. [راه حل عملی] پیاده‌سازی قابلیت «جستجوی فازی» (Fuzzy Search) یا استفاده از «تطبیق جزئی» (Partial Matching) برای اینکه جستجوی «عیار» به «معیار پذیرش» ختم شود.\n3. [مستندسازی] ایجاد یک «واژه‌نامه مترادف‌ها» (Synonym Mapping) در تنظیمات چت‌بات که کلمات کوتاه را به مفاهیم کامل نگاشت کند.\n4. [پیگیری و نظارت] فعال‌سازی بازخورد کاربر (لایک/دیس‌لایک) در انتهای پاسخ‌های چت‌بات برای شناسایی دقیق‌تر اسناد نامرتبط.\n\n**سوابق و موارد مشابه**\nدر حال حاضر هیچ تجربه ثبت‌شده‌ای در سامانه برای این مورد خاص وجود ندارد. با این حال، بر اساس تجربیات عمومی در سیستم‌های مشابه، تیم‌های فنی معمولاً با استفاده از «تکنیک‌های بردارسازی متن» (Embedding) و «جستجوی معنایی» (Semantic Search) به جای جستجوی کلمه‌ای ساده، این مشکل را حل کرده‌اند.\n\n**اطلاعات دیگری از سیستم**\nسیستم فعلی از پایگاه داده اسناد متنی استفاده می‌کند. پیشنهاد می‌شود بررسی کنید که آیا اسناد شما دارای «متادیتای» (Metadata) کافی هستند یا خیر. اگر اسناد فاقد تگ‌های دسته‌بندی باشند، موتور جستجو در اولویت‌بندی نتایج دچار سردرگمی می‌شود.\n\n**نتیجه­گیری**\nمشکل فعلی به دلیل عدم تطابق میان عبارات جستجو شده و عناوین اسناد است. قدم بعدی، پیاده‌سازی یک نگاشت مترادف‌ها (Synonym Mapping) برای کلمات کلیدی پرکاربرد است تا دقت بازیابی افزایش یابد.\n\n**نتیجه‌گیری**\nابتدا پیشنهادهای بالا را به ترتیب اجرا کنید و نتیجه را در همین تسک ثبت کنید تا برای همکاران بعدی به تجربه تبدیل شود.','gapgpt','[]',7108,'2026-12-14 08:57:11');
/*!40000 ALTER TABLE `agent_suggestions` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `api_health_checks`
--

DROP TABLE IF EXISTS `api_health_checks`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `api_health_checks` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `checked_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `endpoint` varchar(255) NOT NULL,
  `status_code` int NOT NULL,
  `ok` tinyint(1) NOT NULL,
  `problem` mediumtext NOT NULL DEFAULT (_utf8mb4''),
  `solution` mediumtext NOT NULL DEFAULT (_utf8mb4''),
  `detail` mediumtext NOT NULL DEFAULT (_utf8mb4''),
  `latency_ms` int NOT NULL DEFAULT '0',
  PRIMARY KEY (`id`),
  KEY `api_health_checked_idx` (`checked_at` DESC)
) ENGINE=InnoDB AUTO_INCREMENT=82 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `api_health_checks`
--

LOCK TABLES `api_health_checks` WRITE;
/*!40000 ALTER TABLE `api_health_checks` DISABLE KEYS */;
INSERT INTO `api_health_checks` VALUES (1,'2026-12-12 05:47:50','/api/health',200,1,'','','{\"ok\":true,\"time\":\"2026-12-12T05:47:50Z\"}\n',1),(2,'2026-12-12 05:47:50','MySQL',200,1,'','','کاربران: 1 · تسکها: 0 · لاگها: 18',4),(3,'2026-12-12 05:47:50','تنظیمات ایجنت',200,1,'','','بدون کلید API؛ ایجنت از پایگاه دانش پاسخ میدهد.',0),(4,'2026-12-13 06:31:31','/api/health',200,1,'','','{\"ok\":true,\"time\":\"2026-12-13T06:31:29Z\"}\n',0),(5,'2026-12-13 06:31:31','MySQL',200,1,'','','کاربران: 1 · تسکها: 0 · لاگها: 59',2),(6,'2026-12-13 06:31:31','تنظیمات ایجنت',200,1,'','','مدل فعلی: gpt-4o-mini · 122 مدل در دسترس',1454),(7,'2026-12-13 17:47:24','/api/health',200,1,'','','{\"ok\":true,\"time\":\"2026-12-13T17:47:24Z\"}\n',0),(8,'2026-12-13 17:47:24','MySQL',200,1,'','','کاربران: 2 · تسکها: 0 · لاگها: 107',5),(9,'2026-12-13 17:47:24','تنظیمات ایجنت',502,0,'کلید یا آدرس سرویس هوش مصنوعی کار نمیکند.','کلید GapGPT و آدرس سرویس را در پنل API بررسی کنید.','کد پاسخ 401: {\"error\":{\"code\":\"invalid_api_key\",\"message\":\"This API key does not exist or was deleted. Check the key you are sending, or create a new one (request id: 202612131747244784892278268d9d6AkNGhdg4)\",\"type\":\"authentication_e',61),(10,'2026-12-13 17:47:37','/api/health',200,1,'','','{\"ok\":true,\"time\":\"2026-12-13T17:47:37Z\"}\n',0),(11,'2026-12-13 17:47:37','MySQL',200,1,'','','کاربران: 2 · تسکها: 0 · لاگها: 109',1),(12,'2026-12-13 17:47:37','تنظیمات ایجنت',502,0,'کلید یا آدرس سرویس هوش مصنوعی کار نمیکند.','کلید GapGPT و آدرس سرویس را در پنل API بررسی کنید.','کد پاسخ 401: {\"error\":{\"code\":\"invalid_api_key\",\"message\":\"This API key does not exist or was deleted. Check the key you are sending, or create a new one (request id: 202612131747375205625128268d9d6W9xw7yL3)\",\"type\":\"authentication_e',103),(13,'2026-12-13 17:47:45','/api/health',200,1,'','','{\"ok\":true,\"time\":\"2026-12-13T17:47:44Z\"}\n',0),(14,'2026-12-13 17:47:45','MySQL',200,1,'','','کاربران: 2 · تسکها: 0 · لاگها: 113',0),(15,'2026-12-13 17:47:45','تنظیمات ایجنت',502,0,'کلید یا آدرس سرویس هوش مصنوعی کار نمیکند.','کلید GapGPT و آدرس سرویس را در پنل API بررسی کنید.','کد پاسخ 401: {\"error\":{\"code\":\"invalid_api_key\",\"message\":\"This API key does not exist or was deleted. Check the key you are sending, or create a new one (request id: 202612131747449466492968268d9d66dCimXX2)\",\"type\":\"authentication_e',997),(16,'2026-12-13 18:01:13','/api/health',200,1,'','','{\"ok\":true,\"time\":\"2026-12-13T18:01:13Z\"}\n',0),(17,'2026-12-13 18:01:13','MySQL',200,1,'','','کاربران: 2 · تسکها: 0 · لاگها: 126',2),(18,'2026-12-13 18:01:13','تنظیمات ایجنت',502,0,'کلید یا آدرس سرویس هوش مصنوعی کار نمیکند.','کلید GapGPT و آدرس سرویس را در پنل API بررسی کنید.','کد پاسخ 401: {\"error\":{\"code\":\"invalid_api_key\",\"message\":\"This API key does not exist or was deleted. Check the key you are sending, or create a new one (request id: 202612131801136845061928268d9d6aTYNJPnm)\",\"type\":\"authentication_e',274),(19,'2026-12-13 18:01:18','/api/health',200,1,'','','{\"ok\":true,\"time\":\"2026-12-13T18:01:18Z\"}\n',0),(20,'2026-12-13 18:01:18','MySQL',200,1,'','','کاربران: 2 · تسکها: 0 · لاگها: 128',1),(21,'2026-12-13 18:01:18','تنظیمات ایجنت',502,0,'کلید یا آدرس سرویس هوش مصنوعی کار نمیکند.','کلید GapGPT و آدرس سرویس را در پنل API بررسی کنید.','کد پاسخ 401: {\"error\":{\"code\":\"invalid_api_key\",\"message\":\"This API key does not exist or was deleted. Check the key you are sending, or create a new one (request id: 202612131801180185970128268d9d6MOqQFg70)\",\"type\":\"authentication_e',67),(22,'2026-12-13 20:02:04','/api/health',200,1,'','','{\"ok\":true,\"time\":\"2026-12-13T20:02:04Z\"}\n',2),(23,'2026-12-13 20:02:04','MySQL',200,1,'','','کاربران: 2 · تسکها: 0 · لاگها: 153',4),(24,'2026-12-13 20:02:04','تنظیمات ایجنت',200,1,'','','بدون کلید API؛ ایجنت از پایگاه دانش پاسخ میدهد.',0),(25,'2026-12-13 22:03:02','/api/health',200,1,'','','{\"ok\":true,\"time\":\"2026-12-13T22:03:02Z\"}\n',1),(26,'2026-12-13 22:03:02','MySQL',200,1,'','','کاربران: 2 · تسکها: 0 · لاگها: 164',13),(27,'2026-12-13 22:03:02','تنظیمات ایجنت',200,1,'','','بدون کلید API؛ ایجنت از پایگاه دانش پاسخ میدهد.',0),(28,'2026-12-14 00:03:02','/api/health',200,1,'','','{\"ok\":true,\"time\":\"2026-12-14T00:03:02Z\"}\n',1),(29,'2026-12-14 00:03:02','MySQL',200,1,'','','کاربران: 2 · تسکها: 0 · لاگها: 164',11),(30,'2026-12-14 00:03:02','تنظیمات ایجنت',200,1,'','','بدون کلید API؛ ایجنت از پایگاه دانش پاسخ میدهد.',0),(31,'2026-12-14 02:03:02','/api/health',200,1,'','','{\"ok\":true,\"time\":\"2026-12-14T02:03:02Z\"}\n',2),(32,'2026-12-14 02:03:02','MySQL',200,1,'','','کاربران: 2 · تسکها: 0 · لاگها: 164',38),(33,'2026-12-14 02:03:02','تنظیمات ایجنت',200,1,'','','بدون کلید API؛ ایجنت از پایگاه دانش پاسخ میدهد.',0),(34,'2026-12-14 04:03:02','/api/health',200,1,'','','{\"ok\":true,\"time\":\"2026-12-14T04:03:02Z\"}\n',1),(35,'2026-12-14 04:03:02','MySQL',200,1,'','','کاربران: 2 · تسکها: 0 · لاگها: 164',12),(36,'2026-12-14 04:03:02','تنظیمات ایجنت',200,1,'','','بدون کلید API؛ ایجنت از پایگاه دانش پاسخ میدهد.',0),(37,'2026-12-14 06:03:02','/api/health',200,1,'','','{\"ok\":true,\"time\":\"2026-12-14T06:03:02Z\"}\n',0),(38,'2026-12-14 06:03:02','MySQL',200,1,'','','کاربران: 7 · تسکها: 0 · لاگها: 181',4),(39,'2026-12-14 06:03:02','تنظیمات ایجنت',200,1,'','','بدون کلید API؛ ایجنت از پایگاه دانش پاسخ میدهد.',0),(40,'2026-12-14 06:11:05','/api/health',200,1,'','','{\"ok\":true,\"time\":\"2026-12-14T06:11:05Z\"}\n',0),(41,'2026-12-14 06:11:05','MySQL',200,1,'','','کاربران: 7 · تسکها: 0 · لاگها: 189',2),(42,'2026-12-14 06:11:05','تنظیمات ایجنت',200,1,'','','مدل فعلی: gpt-4o-mini · 122 مدل در دسترس',327),(43,'2026-12-14 06:11:16','/api/health',200,1,'','','{\"ok\":true,\"time\":\"2026-12-14T06:11:16Z\"}\n',0),(44,'2026-12-14 06:11:16','MySQL',200,1,'','','کاربران: 7 · تسکها: 0 · لاگها: 191',0),(45,'2026-12-14 06:11:16','تنظیمات ایجنت',200,1,'','','مدل فعلی: gpt-4o-mini · 122 مدل در دسترس',40),(46,'2026-12-14 08:17:04','/api/health',200,1,'','','{\"ok\":true,\"time\":\"2026-12-14T08:17:03Z\"}\n',1),(47,'2026-12-14 08:17:04','MySQL',200,1,'','','کاربران: 8 · تسکها: 0 · لاگها: 249',9),(48,'2026-12-14 08:17:04','تنظیمات ایجنت',200,1,'','','مدل فعلی: gemini-3.1-flash-lite · 122 مدل در دسترس',1206),(49,'2026-12-14 10:18:04','/api/health',200,1,'','','{\"ok\":true,\"time\":\"2026-12-14T10:18:03Z\"}\n',1),(50,'2026-12-14 10:18:04','MySQL',200,1,'','','کاربران: 8 · تسکها: 3 · لاگها: 310',15),(51,'2026-12-14 10:18:04','تنظیمات ایجنت',200,1,'','','مدل فعلی: gemini-3.1-flash-lite · 122 مدل در دسترس',429),(52,'2026-12-14 12:19:03','/api/health',200,1,'','','{\"ok\":true,\"time\":\"2026-12-14T12:19:03Z\"}\n',1),(53,'2026-12-14 12:19:03','MySQL',200,1,'','','کاربران: 8 · تسکها: 6 · لاگها: 379',16),(54,'2026-12-14 12:19:03','تنظیمات ایجنت',200,1,'','','مدل فعلی: gemini-3.1-flash-lite · 122 مدل در دسترس',228),(55,'2026-12-14 14:19:03','/api/health',200,1,'','','{\"ok\":true,\"time\":\"2026-12-14T14:19:03Z\"}\n',1),(56,'2026-12-14 14:19:03','MySQL',200,1,'','','کاربران: 8 · تسکها: 6 · لاگها: 382',23),(57,'2026-12-14 14:19:03','تنظیمات ایجنت',200,1,'','','مدل فعلی: gemini-3.1-flash-lite · 122 مدل در دسترس',41),(58,'2026-12-14 16:19:03','/api/health',200,1,'','','{\"ok\":true,\"time\":\"2026-12-14T16:19:03Z\"}\n',1),(59,'2026-12-14 16:19:03','MySQL',200,1,'','','کاربران: 8 · تسکها: 6 · لاگها: 382',32),(60,'2026-12-14 16:19:03','تنظیمات ایجنت',200,1,'','','مدل فعلی: gemini-3.1-flash-lite · 122 مدل در دسترس',67),(61,'2026-12-14 18:19:10','/api/health',200,1,'','','{\"ok\":true,\"time\":\"2026-12-14T18:19:03Z\"}\n',14),(62,'2026-12-14 18:19:10','MySQL',200,1,'','','کاربران: 8 · تسکها: 6 · لاگها: 382',58),(63,'2026-12-14 18:19:10','تنظیمات ایجنت',200,1,'','','مدل فعلی: gemini-3.1-flash-lite · 122 مدل در دسترس',6715),(64,'2026-12-14 20:20:04','/api/health',200,1,'','','{\"ok\":true,\"time\":\"2026-12-14T20:20:03Z\"}\n',3),(65,'2026-12-14 20:20:04','MySQL',200,1,'','','کاربران: 8 · تسکها: 6 · لاگها: 382',23),(66,'2026-12-14 20:20:04','تنظیمات ایجنت',200,1,'','','مدل فعلی: gemini-3.1-flash-lite · 122 مدل در دسترس',993),(67,'2026-12-14 22:21:04','/api/health',200,1,'','','{\"ok\":true,\"time\":\"2026-12-14T22:21:03Z\"}\n',2),(68,'2026-12-14 22:21:04','MySQL',200,1,'','','کاربران: 8 · تسکها: 6 · لاگها: 382',12),(69,'2026-12-14 22:21:04','تنظیمات ایجنت',200,1,'','','مدل فعلی: gemini-3.1-flash-lite · 122 مدل در دسترس',268),(70,'2026-12-15 00:22:03','/api/health',200,1,'','','{\"ok\":true,\"time\":\"2026-12-15T00:22:03Z\"}\n',4),(71,'2026-12-15 00:22:03','MySQL',200,1,'','','کاربران: 8 · تسکها: 6 · لاگها: 382',24),(72,'2026-12-15 00:22:03','تنظیمات ایجنت',200,1,'','','مدل فعلی: gemini-3.1-flash-lite · 121 مدل در دسترس',240),(73,'2026-12-15 02:22:03','/api/health',200,1,'','','{\"ok\":true,\"time\":\"2026-12-15T02:22:03Z\"}\n',1),(74,'2026-12-15 02:22:03','MySQL',200,1,'','','کاربران: 8 · تسکها: 6 · لاگها: 382',14),(75,'2026-12-15 02:22:03','تنظیمات ایجنت',200,1,'','','مدل فعلی: gemini-3.1-flash-lite · 121 مدل در دسترس',33),(76,'2026-12-15 04:22:04','/api/health',200,1,'','','{\"ok\":true,\"time\":\"2026-12-15T04:22:03Z\"}\n',6),(77,'2026-12-15 04:22:04','MySQL',200,1,'','','کاربران: 8 · تسکها: 6 · لاگها: 382',147),(78,'2026-12-15 04:22:04','تنظیمات ایجنت',200,1,'','','مدل فعلی: gemini-3.1-flash-lite · 121 مدل در دسترس',188),(79,'2026-12-15 06:23:03','/api/health',200,1,'','','{\"ok\":true,\"time\":\"2026-12-15T06:23:03Z\"}\n',26),(80,'2026-12-15 06:23:03','MySQL',200,1,'','','کاربران: 8 · تسکها: 6 · لاگها: 382',42),(81,'2026-12-15 06:23:03','تنظیمات ایجنت',200,1,'','','مدل فعلی: gemini-3.1-flash-lite · 121 مدل در دسترس',132);
/*!40000 ALTER TABLE `api_health_checks` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `app_settings`
--

DROP TABLE IF EXISTS `app_settings`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `app_settings` (
  `key` varchar(255) NOT NULL,
  `value` varchar(255) NOT NULL DEFAULT '',
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `app_settings`
--

LOCK TABLES `app_settings` WRITE;
/*!40000 ALTER TABLE `app_settings` DISABLE KEYS */;
INSERT INTO `app_settings` VALUES ('api_health_enabled','1','2026-12-13 17:47:41'),('api_health_interval_minutes','120','2026-12-13 17:47:41'),('api_health_last_run','2026-12-15T06:23:03Z','2026-12-15 06:23:03'),('llm_api_key','sk-jw53u0f59llpOqGESYW6MDK3CdZcOpGEWO8TLRh8ZCehFfOy','2026-12-14 06:10:47'),('llm_base_url','https://api.gapgpt.ir/v1','2026-12-14 06:10:47'),('llm_model','gemini-3.1-flash-lite','2026-12-14 06:12:24'),('reward_threshold','100','2026-12-11 13:22:02');
/*!40000 ALTER TABLE `app_settings` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `audit_logs`
--

DROP TABLE IF EXISTS `audit_logs`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `audit_logs` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `user_id` bigint DEFAULT NULL,
  `username` varchar(255) NOT NULL DEFAULT '',
  `role` varchar(255) NOT NULL DEFAULT '',
  `org_id` bigint DEFAULT NULL,
  `action` varchar(255) NOT NULL,
  `category` varchar(255) NOT NULL DEFAULT 'system',
  `entity` varchar(255) NOT NULL DEFAULT '',
  `entity_id` varchar(255) NOT NULL DEFAULT '',
  `detail` mediumtext NOT NULL DEFAULT (_utf8mb4''),
  `ip` varchar(255) NOT NULL DEFAULT '',
  `user_agent` varchar(255) NOT NULL DEFAULT '',
  `method` varchar(255) NOT NULL DEFAULT '',
  `path` varchar(255) NOT NULL DEFAULT '',
  `status` int NOT NULL DEFAULT '0',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `audit_created` (`created_at` DESC),
  KEY `audit_cat` (`category`,`created_at` DESC),
  KEY `audit_user` (`user_id`,`created_at` DESC)
) ENGINE=InnoDB AUTO_INCREMENT=383 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `audit_logs`
--

LOCK TABLES `audit_logs` WRITE;
/*!40000 ALTER TABLE `audit_logs` DISABLE KEYS */;
INSERT INTO `audit_logs` VALUES (1,NULL,'','',NULL,'ورود ناموفق','auth','user','admin','نام کاربری یا رمز عبور نادرست است.','89.198.241.149','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-11 13:47:58'),(2,NULL,'','',NULL,'ورود ناموفق','auth','user','admin','نام کاربری یا رمز عبور نادرست است.','89.198.241.149','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-11 13:48:05'),(3,NULL,'','',NULL,'ورود ناموفق','auth','user','admin','نام کاربری یا رمز عبور نادرست است.','89.198.241.149','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-11 13:48:10'),(4,NULL,'','',NULL,'ورود ناموفق','auth','user','admin','نام کاربری یا رمز عبور نادرست است.','89.198.241.149','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-11 13:48:25'),(5,NULL,'','',NULL,'ورود ناموفق','auth','user','dev','نام کاربری یا رمز عبور نادرست است.','89.198.241.149','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-11 13:48:49'),(6,NULL,'','',NULL,'ورود ناموفق','auth','user','dev','نام کاربری یا رمز عبور نادرست است.','89.198.241.149','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-11 13:49:28'),(7,NULL,'','',NULL,'ورود ناموفق','auth','user','admin','نام کاربری یا رمز عبور نادرست است.','89.198.241.149','Mozilla/5.0 (Linux; Android 16; Pixel 10) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Mobile Safari/537.36','POST','/api/auth/login',0,'2026-12-11 13:50:54'),(8,NULL,'','',NULL,'ورود ناموفق','auth','user','admin','نام کاربری یا رمز عبور نادرست است.','89.198.241.149','Mozilla/5.0 (Linux; Android 16; Pixel 10) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Mobile Safari/537.36','POST','/api/auth/login',0,'2026-12-11 13:51:15'),(9,NULL,'','',NULL,'ورود ناموفق','auth','user','admin','نام کاربری یا رمز عبور نادرست است.','89.198.241.149','Mozilla/5.0 (Linux; Android 16; Pixel 10) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Mobile Safari/537.36','POST','/api/auth/login',0,'2026-12-11 13:53:39'),(10,1,'admin','super_admin',NULL,'ورود','auth','user','admin','','89.198.241.149','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-11 14:03:06'),(11,1,'admin','super_admin',NULL,'ورود','auth','user','admin','','89.198.241.149','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-11 14:06:29'),(12,1,'admin','super_admin',NULL,'ورود','auth','user','admin','','193.41.86.234','Mozilla/5.0 (iPhone; CPU iPhone OS 18_3_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.3.1 Mobile/22D72 Safari/604.1','POST','/api/auth/login',0,'2026-12-11 14:08:13'),(13,1,'admin','super_admin',NULL,'ورود','auth','user','admin','','188.229.33.153','Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Mobile Safari/537.36','POST','/api/auth/login',0,'2026-12-11 14:10:45'),(14,1,'admin','super_admin',NULL,'ورود','auth','user','admin','','2.187.120.174','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-11 14:24:18'),(15,1,'admin','super_admin',NULL,'ورود','auth','user','admin','','5.211.152.103','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-12 05:39:23'),(16,1,'admin','super_admin',NULL,'تغییر رمز عبور','auth','auth','','','5.211.152.103','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/password',0,'2026-12-12 05:41:28'),(17,1,'admin','super_admin',NULL,'تست اتصال به مدل','system','system','','','5.211.152.103','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm/test',0,'2026-12-12 05:44:46'),(18,1,'admin','super_admin',NULL,'تست اتصال به مدل','system','system','','','5.211.152.103','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm/test',0,'2026-12-12 05:45:51'),(19,1,'admin','super_admin',NULL,'اجرای تست سلامت سرویسها','system','system','api_health','3 بررسی','5.211.152.103','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/api/health/run',0,'2026-12-12 05:47:50'),(20,1,'admin','super_admin',NULL,'اجرای فوری تست سلامت','system','system','','','5.211.152.103','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/api/health/run',0,'2026-12-12 05:47:50'),(21,1,'admin','super_admin',NULL,'ورود','auth','user','admin','','80.253.147.222','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/137.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-12 05:54:43'),(22,NULL,'','',NULL,'ورود ناموفق','auth','user','admin','نام کاربری یا رمز عبور نادرست است.','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-12 09:24:19'),(23,NULL,'','',NULL,'ورود ناموفق','auth','user','admin','نام کاربری یا رمز عبور نادرست است.','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-12 09:24:26'),(24,NULL,'','',NULL,'ورود ناموفق','auth','user','admin','نام کاربری یا رمز عبور نادرست است. (2 تلاش باقی‌مانده)','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-12 09:24:26'),(25,NULL,'','',NULL,'ورود ناموفق','auth','user','admin','نام کاربری یا رمز عبور نادرست است. (1 تلاش باقی‌مانده)','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-12 09:24:36'),(26,NULL,'','',NULL,'ورود ناموفق','auth','user','admin','رمز نادرست است. حساب به مدت 15 دقیقه قفل شد.','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-12 09:24:37'),(27,1,'admin','super_admin',NULL,'ورود','auth','user','admin','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-12 10:05:39'),(28,1,'admin','super_admin',NULL,'تست اتصال به مدل','system','system','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm/test',0,'2026-12-12 10:07:34'),(29,1,'admin','super_admin',NULL,'تست اتصال به مدل','system','system','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm/test',0,'2026-12-12 10:08:02'),(30,1,'admin','super_admin',NULL,'تست اتصال به مدل','system','system','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm/test',0,'2026-12-12 10:08:22'),(31,1,'admin','super_admin',NULL,'تست اتصال به مدل','system','system','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm/test',0,'2026-12-12 10:18:38'),(32,1,'admin','super_admin',NULL,'تست اتصال به مدل','system','system','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm/test',0,'2026-12-12 10:18:44'),(33,1,'admin','super_admin',NULL,'تست اتصال به مدل','system','system','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm/test',0,'2026-12-12 10:18:54'),(34,1,'admin','super_admin',NULL,'تست اتصال به مدل','system','system','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm/test',0,'2026-12-12 10:19:48'),(35,1,'admin','super_admin',NULL,'تست اتصال به مدل','system','system','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm/test',0,'2026-12-12 10:19:57'),(36,1,'admin','super_admin',NULL,'تست اتصال به مدل','system','system','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm/test',0,'2026-12-12 10:40:32'),(37,1,'admin','super_admin',NULL,'ذخیره تنظیمات هوش مصنوعی','system','settings','llm','gpt-4o-mini · https://api.gapgpt.ir/v1','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm',0,'2026-12-12 10:40:34'),(38,1,'admin','super_admin',NULL,'ذخیره کلید و مدل هوش مصنوعی','system','system','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm',0,'2026-12-12 10:40:34'),(39,1,'admin','super_admin',NULL,'ذخیره تنظیمات هوش مصنوعی','system','settings','llm','gpt-4o-mini · https://api.gapgpt.ir/v1','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm',0,'2026-12-12 10:40:55'),(40,1,'admin','super_admin',NULL,'ذخیره کلید و مدل هوش مصنوعی','system','system','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm',0,'2026-12-12 10:40:55'),(41,1,'admin','super_admin',NULL,'تست اتصال به مدل','system','system','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm/test',0,'2026-12-12 10:40:59'),(42,1,'admin','super_admin',NULL,'تست اتصال به مدل','system','system','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm/test',0,'2026-12-12 10:44:41'),(43,1,'admin','super_admin',NULL,'ذخیره تنظیمات هوش مصنوعی','system','settings','llm','gpt-4o-mini · https://api.gapgpt.ir/v1','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm',0,'2026-12-12 10:44:44'),(44,1,'admin','super_admin',NULL,'ذخیره کلید و مدل هوش مصنوعی','system','system','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm',0,'2026-12-12 10:44:44'),(45,1,'admin','super_admin',NULL,'تغییر مدل هوش مصنوعی','system','settings','llm','gpt-4o-mini','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm/set-model',0,'2026-12-12 10:45:00'),(46,1,'admin','super_admin',NULL,'تغییر مدل هوش مصنوعی','system','system','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm/set-model',0,'2026-12-12 10:45:00'),(47,1,'admin','super_admin',NULL,'تست اتصال به مدل','system','system','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm/test',0,'2026-12-12 10:45:04'),(48,1,'admin','super_admin',NULL,'ذخیره تنظیمات هوش مصنوعی','system','settings','llm','gpt-4o-mini · https://api.gapgpt.ir/v1','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm',0,'2026-12-12 10:45:06'),(49,1,'admin','super_admin',NULL,'ذخیره کلید و مدل هوش مصنوعی','system','system','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm',0,'2026-12-12 10:45:06'),(50,1,'admin','super_admin',NULL,'ورود','auth','user','admin','','193.41.86.234','Mozilla/5.0 (iPhone; CPU iPhone OS 18_3_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.3.1 Mobile/22D72 Safari/604.1','POST','/api/auth/login',0,'2026-12-12 13:58:34'),(51,NULL,'','',NULL,'ورود ناموفق','auth','user','admin','نام کاربری یا رمز عبور نادرست است.','109.108.190.61','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-12 15:16:50'),(52,NULL,'','',NULL,'ورود ناموفق','auth','user','admin','نام کاربری یا رمز عبور نادرست است.','109.108.190.61','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-12 15:17:24'),(53,1,'admin','super_admin',NULL,'ورود','auth','user','admin','','109.108.190.61','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-12 15:17:58'),(54,1,'admin','super_admin',NULL,'ورود','auth','user','admin','','80.253.147.222','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/137.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-13 05:54:46'),(55,1,'admin','super_admin',NULL,'خروجی اکسل','export','export','Users','فهرست کاربران (1 ردیف)','80.253.147.222','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/137.0.0.0 Safari/537.36','GET','/api/users',0,'2026-12-13 06:29:26'),(56,1,'admin','super_admin',NULL,'تعریف سمت','user','job_title','1','ادمین','80.253.147.222','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/137.0.0.0 Safari/537.36','POST','/api/job-titles',0,'2026-12-13 06:29:57'),(57,1,'admin','super_admin',NULL,'تعریف سمت جدید','user','users','','','80.253.147.222','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/137.0.0.0 Safari/537.36','POST','/api/job-titles',0,'2026-12-13 06:29:57'),(58,1,'admin','super_admin',NULL,'تنظیم زمانبندی تست سلامت','system','system','api_health','هر 120 دقیقه','80.253.147.222','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/137.0.0.0 Safari/537.36','POST','/api/admin/api/health/config',0,'2026-12-13 06:31:28'),(59,1,'admin','super_admin',NULL,'تنظیم زمان تست سلامت','system','system','','','80.253.147.222','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/137.0.0.0 Safari/537.36','POST','/api/admin/api/health/config',0,'2026-12-13 06:31:28'),(60,1,'admin','super_admin',NULL,'اجرای تست سلامت سرویسها','system','system','api_health','3 بررسی','80.253.147.222','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/137.0.0.0 Safari/537.36','POST','/api/admin/api/health/run',0,'2026-12-13 06:31:31'),(61,1,'admin','super_admin',NULL,'اجرای فوری تست سلامت','system','system','','','80.253.147.222','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/137.0.0.0 Safari/537.36','POST','/api/admin/api/health/run',0,'2026-12-13 06:31:31'),(62,1,'admin','super_admin',NULL,'ورود','auth','user','admin','','178.252.140.6','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-13 06:52:32'),(63,1,'admin','super_admin',NULL,'ایجاد سازمان','user','orgs','','','178.252.140.6','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/orgs',0,'2026-12-13 07:00:54'),(64,1,'admin','super_admin',NULL,'ایجاد واحد','user','orgs','','','178.252.140.6','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/units',0,'2026-12-13 07:01:27'),(65,1,'admin','super_admin',NULL,'ایجاد واحد','user','orgs','','','178.252.140.6','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/units',0,'2026-12-13 07:02:39'),(66,1,'admin','super_admin',NULL,'تعریف سمت','user','job_title','2','it','178.252.140.6','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/job-titles',0,'2026-12-13 07:11:04'),(67,1,'admin','super_admin',NULL,'تعریف سمت جدید','user','users','','','178.252.140.6','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/job-titles',0,'2026-12-13 07:11:04'),(68,1,'admin','super_admin',NULL,'ایجاد کاربر','user','user','heliyaghafoori','مهندس نرم‌افزار','178.252.140.6','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/users',0,'2026-12-13 07:11:28'),(69,1,'admin','super_admin',NULL,'ایجاد کاربر','user','users','','','178.252.140.6','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/users',0,'2026-12-13 07:11:28'),(70,1,'admin','super_admin',NULL,'ایجاد واحد','user','orgs','','','178.252.140.6','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/units',0,'2026-12-13 07:12:02'),(71,1,'admin','super_admin',NULL,'ایجاد سازمان','user','orgs','','','80.253.147.222','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/137.0.0.0 Safari/537.36','POST','/api/orgs',0,'2026-12-13 10:30:35'),(72,NULL,'','',NULL,'ورود ناموفق','auth','user','admin','نام کاربری یا رمز عبور نادرست است.','109.108.190.61','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-13 10:51:06'),(73,NULL,'','',NULL,'ورود ناموفق','auth','user','admin','نام کاربری یا رمز عبور نادرست است.','109.108.190.61','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-13 10:51:18'),(74,1,'admin','super_admin',NULL,'ورود','auth','user','admin','','109.108.190.61','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-13 10:51:24'),(75,1,'admin','super_admin',NULL,'ویرایش سمت','user','job_title','2','it → کارآموز','109.108.190.61','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/job-titles/2',0,'2026-12-13 10:52:25'),(76,1,'admin','super_admin',NULL,'ویرایش سمت','user','users','','','109.108.190.61','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/job-titles/2',0,'2026-12-13 10:52:25'),(77,NULL,'','',NULL,'ورود ناموفق','auth','user','admin','نام کاربری یا رمز عبور نادرست است.','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-13 16:09:24'),(78,1,'admin','super_admin',NULL,'ورود','auth','user','admin','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-13 16:09:43'),(79,1,'admin','super_admin',NULL,'ایجاد واحد','user','orgs','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/units',0,'2026-12-13 16:10:51'),(80,1,'admin','super_admin',NULL,'ایجاد سازمان','user','orgs','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/orgs',0,'2026-12-13 16:11:07'),(81,1,'admin','super_admin',NULL,'ایجاد واحد','user','orgs','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/units',0,'2026-12-13 16:43:20'),(82,1,'admin','super_admin',NULL,'ویرایش سازمان و سقف کاربران','user','orgs','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/orgs/3',0,'2026-12-13 16:43:45'),(83,1,'admin','super_admin',NULL,'ویرایش کاربر','user','users','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/2',0,'2026-12-13 16:44:37'),(84,1,'admin','super_admin',NULL,'حذف واحد','system','unit','4','نرم افزاری','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','DELETE','/api/units/4',0,'2026-12-13 16:44:52'),(85,1,'admin','super_admin',NULL,'حذف واحد','user','orgs','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','DELETE','/api/units/4',0,'2026-12-13 16:44:52'),(86,1,'admin','super_admin',NULL,'حذف واحد','system','unit','2','IT','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','DELETE','/api/units/2',0,'2026-12-13 16:44:56'),(87,1,'admin','super_admin',NULL,'حذف واحد','user','orgs','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','DELETE','/api/units/2',0,'2026-12-13 16:44:56'),(88,1,'admin','super_admin',NULL,'ویرایش کاربر','user','users','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/2',0,'2026-12-13 16:45:11'),(89,1,'admin','super_admin',NULL,'ویرایش کاربر','user','users','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/2',0,'2026-12-13 16:47:20'),(90,1,'admin','super_admin',NULL,'ورود','auth','user','admin','','2.187.121.84','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-13 17:28:44'),(91,1,'admin','super_admin',NULL,'حذف سازمان','system','organization','3','ی','2.187.121.84','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','DELETE','/api/orgs/3',0,'2026-12-13 17:28:53'),(92,1,'admin','super_admin',NULL,'حذف سازمان','user','orgs','','','2.187.121.84','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','DELETE','/api/orgs/3',0,'2026-12-13 17:28:53'),(93,1,'admin','super_admin',NULL,'ویرایش سازمان و سقف کاربران','user','orgs','','','2.187.121.84','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/orgs/1',0,'2026-12-13 17:28:58'),(94,1,'admin','super_admin',NULL,'ویرایش سازمان و سقف کاربران','user','orgs','','','2.187.121.84','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/orgs/2',0,'2026-12-13 17:29:12'),(95,1,'admin','super_admin',NULL,'ویرایش کاربر','user','users','','','2.187.121.84','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/2',0,'2026-12-13 17:37:34'),(96,1,'admin','super_admin',NULL,'حذف واحد','system','unit','1','توسعه نرم افزار','2.187.121.84','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','DELETE','/api/units/1',0,'2026-12-13 17:37:39'),(97,1,'admin','super_admin',NULL,'حذف واحد','user','orgs','','','2.187.121.84','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','DELETE','/api/units/1',0,'2026-12-13 17:37:39'),(98,1,'admin','super_admin',NULL,'حذف واحد','system','unit','3','توسه نرم افزار','2.187.121.84','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','DELETE','/api/units/3',0,'2026-12-13 17:37:41'),(99,1,'admin','super_admin',NULL,'حذف واحد','user','orgs','','','2.187.121.84','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','DELETE','/api/units/3',0,'2026-12-13 17:37:41'),(100,1,'admin','super_admin',NULL,'ایجاد واحد','user','orgs','','','2.187.121.84','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/units',0,'2026-12-13 17:38:19'),(101,1,'admin','super_admin',NULL,'ویرایش کاربر','user','users','','','2.187.121.84','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/2',0,'2026-12-13 17:38:37'),(102,1,'admin','super_admin',NULL,'حذف سازمان','system','organization','1','نکسترون','2.187.121.84','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','DELETE','/api/orgs/1',0,'2026-12-13 17:44:39'),(103,1,'admin','super_admin',NULL,'حذف سازمان','user','orgs','','','2.187.121.84','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','DELETE','/api/orgs/1',0,'2026-12-13 17:44:39'),(104,1,'admin','super_admin',NULL,'ویرایش کاربر','user','users','','','2.187.121.84','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/2',0,'2026-12-13 17:45:53'),(105,1,'admin','super_admin',NULL,'ویرایش کاربر','user','users','','','2.187.121.84','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/2',0,'2026-12-13 17:46:53'),(106,1,'admin','super_admin',NULL,'حذف واحد','system','unit','5','تسعه','2.187.121.84','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','DELETE','/api/units/5',0,'2026-12-13 17:47:00'),(107,1,'admin','super_admin',NULL,'حذف واحد','user','orgs','','','2.187.121.84','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','DELETE','/api/units/5',0,'2026-12-13 17:47:00'),(108,1,'admin','super_admin',NULL,'اجرای تست سلامت سرویسها','system','system','api_health','3 بررسی','2.187.121.84','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/api/health/run',0,'2026-12-13 17:47:24'),(109,1,'admin','super_admin',NULL,'اجرای فوری تست سلامت','system','system','','','2.187.121.84','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/api/health/run',0,'2026-12-13 17:47:24'),(110,1,'admin','super_admin',NULL,'اجرای تست سلامت سرویسها','system','system','api_health','3 بررسی','2.187.121.84','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/api/health/run',0,'2026-12-13 17:47:37'),(111,1,'admin','super_admin',NULL,'اجرای فوری تست سلامت','system','system','','','2.187.121.84','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/api/health/run',0,'2026-12-13 17:47:37'),(112,1,'admin','super_admin',NULL,'تنظیم زمانبندی تست سلامت','system','system','api_health','هر 120 دقیقه','2.187.121.84','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/api/health/config',0,'2026-12-13 17:47:41'),(113,1,'admin','super_admin',NULL,'تنظیم زمان تست سلامت','system','system','','','2.187.121.84','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/api/health/config',0,'2026-12-13 17:47:41'),(114,1,'admin','super_admin',NULL,'اجرای تست سلامت سرویسها','system','system','api_health','3 بررسی','2.187.121.84','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/api/health/run',0,'2026-12-13 17:47:45'),(115,1,'admin','super_admin',NULL,'اجرای فوری تست سلامت','system','system','','','2.187.121.84','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/api/health/run',0,'2026-12-13 17:47:45'),(116,1,'admin','super_admin',NULL,'ویرایش کاربر','user','users','','','2.187.121.84','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/1',0,'2026-12-13 17:49:41'),(117,1,'admin','super_admin',NULL,'ایجاد واحد','user','orgs','','','2.187.121.84','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/units',0,'2026-12-13 17:52:22'),(118,1,'admin','super_admin',NULL,'ویرایش واحد','user','orgs','','','5.117.14.111','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/units/6',0,'2026-12-13 17:59:20'),(119,1,'admin','super_admin',NULL,'ویرایش واحد','user','orgs','','','5.117.14.111','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/units/7',0,'2026-12-13 17:59:27'),(120,1,'admin','super_admin',NULL,'ویرایش کاربر','user','users','','','5.117.14.111','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/1',0,'2026-12-13 17:59:57'),(121,1,'admin','super_admin',NULL,'ویرایش کاربر','user','users','','','5.117.14.111','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/1',0,'2026-12-13 18:00:08'),(122,1,'admin','super_admin',NULL,'ویرایش کاربر','user','users','','','5.117.14.111','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/1',0,'2026-12-13 18:00:20'),(123,1,'admin','super_admin',NULL,'ویرایش کاربر','user','users','','','5.117.14.111','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/2',0,'2026-12-13 18:00:27'),(124,1,'admin','super_admin',NULL,'ویرایش کاربر','user','users','','','5.117.14.111','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/2',0,'2026-12-13 18:00:36'),(125,1,'admin','super_admin',NULL,'ویرایش کاربر','user','users','','','5.117.14.111','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/1',0,'2026-12-13 18:00:47'),(126,1,'admin','super_admin',NULL,'ویرایش کاربر','user','users','','','5.117.14.111','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/1',0,'2026-12-13 18:01:03'),(127,1,'admin','super_admin',NULL,'اجرای تست سلامت سرویسها','system','system','api_health','3 بررسی','5.117.14.111','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/api/health/run',0,'2026-12-13 18:01:13'),(128,1,'admin','super_admin',NULL,'اجرای فوری تست سلامت','system','system','','','5.117.14.111','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/api/health/run',0,'2026-12-13 18:01:13'),(129,1,'admin','super_admin',NULL,'اجرای تست سلامت سرویسها','system','system','api_health','3 بررسی','5.117.14.111','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/api/health/run',0,'2026-12-13 18:01:18'),(130,1,'admin','super_admin',NULL,'اجرای فوری تست سلامت','system','system','','','5.117.14.111','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/api/health/run',0,'2026-12-13 18:01:18'),(131,1,'admin','super_admin',NULL,'تست اتصال به مدل','system','system','','','5.117.14.111','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm/test',0,'2026-12-13 18:02:10'),(132,1,'admin','super_admin',NULL,'تست اتصال به مدل','system','system','','','5.117.14.111','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm/test',0,'2026-12-13 18:02:23'),(133,1,'admin','super_admin',NULL,'ذخیره تنظیمات هوش مصنوعی','system','settings','llm','gpt-4o-mini · https://api.gapgpt.ir/v1','5.117.14.111','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm',0,'2026-12-13 18:02:30'),(134,1,'admin','super_admin',NULL,'ذخیره کلید و مدل هوش مصنوعی','system','system','','','5.117.14.111','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm',0,'2026-12-13 18:02:30'),(135,1,'admin','super_admin',NULL,'برداشتن کلید هوش مصنوعی','system','settings','llm','','5.117.14.111','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm/clear-key',0,'2026-12-13 18:02:37'),(136,1,'admin','super_admin',NULL,'برداشتن کلید هوش مصنوعی','system','system','','','5.117.14.111','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm/clear-key',0,'2026-12-13 18:02:37'),(137,1,'admin','super_admin',NULL,'تست اتصال به مدل','system','system','','','5.117.14.111','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm/test',0,'2026-12-13 18:02:42'),(138,1,'admin','super_admin',NULL,'تست اتصال به مدل','system','system','','','5.117.14.111','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm/test',0,'2026-12-13 18:02:52'),(139,1,'admin','super_admin',NULL,'تست اتصال به مدل','system','system','','','5.117.14.111','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm/test',0,'2026-12-13 18:06:26'),(140,1,'admin','super_admin',NULL,'ویرایش کاربر','user','users','','','5.117.14.111','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/1',0,'2026-12-13 18:11:10'),(141,1,'admin','super_admin',NULL,'ویرایش کاربر','user','users','','','5.117.14.111','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/1',0,'2026-12-13 18:14:39'),(142,1,'admin','super_admin',NULL,'ویرایش کاربر','user','users','','','5.117.14.111','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/1',0,'2026-12-13 18:15:58'),(143,1,'admin','super_admin',NULL,'ویرایش سازمان و سقف کاربران','user','orgs','','','2.187.121.84','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/orgs/2',0,'2026-12-13 18:17:03'),(144,1,'admin','super_admin',NULL,'ویرایش کاربر','user','users','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/1',0,'2026-12-13 18:33:10'),(145,1,'admin','super_admin',NULL,'ویرایش کاربر','user','users','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/1',0,'2026-12-13 18:35:10'),(146,1,'admin','super_admin',NULL,'ویرایش کاربر','user','users','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/1',0,'2026-12-13 18:37:03'),(147,1,'admin','super_admin',NULL,'ویرایش کاربر','user','users','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/1',0,'2026-12-13 18:39:08'),(148,1,'admin','super_admin',NULL,'ایجاد واحد','user','orgs','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/units',0,'2026-12-13 19:57:36'),(149,1,'admin','super_admin',NULL,'ایجاد سازمان','user','orgs','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/orgs',0,'2026-12-13 19:58:07'),(150,1,'admin','super_admin',NULL,'حذف واحد','system','unit','20','.h7','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','DELETE','/api/units/20',0,'2026-12-13 19:58:14'),(151,1,'admin','super_admin',NULL,'حذف واحد','user','orgs','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','DELETE','/api/units/20',0,'2026-12-13 19:58:14'),(152,1,'admin','super_admin',NULL,'ایجاد واحد','user','orgs','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/units',0,'2026-12-13 19:58:22'),(153,1,'admin','super_admin',NULL,'ویرایش کاربر','user','users','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/2',0,'2026-12-13 19:58:32'),(154,1,'admin','super_admin',NULL,'ورود','auth','user','admin','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-13 20:08:12'),(155,1,'admin','super_admin',NULL,'ویرایش واحد','user','orgs','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/units/21',0,'2026-12-13 20:15:13'),(156,1,'admin','super_admin',NULL,'ویرایش کاربر','user','users','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/1',0,'2026-12-13 20:45:32'),(157,1,'admin','super_admin',NULL,'ویرایش کاربر','user','users','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/1',0,'2026-12-13 20:45:44'),(158,1,'admin','super_admin',NULL,'ویرایش کاربر','user','users','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/1',0,'2026-12-13 20:45:44'),(159,1,'admin','super_admin',NULL,'ویرایش کاربر','user','users','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/1',0,'2026-12-13 20:46:47'),(160,1,'admin','super_admin',NULL,'ویرایش کاربر','user','users','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/1',0,'2026-12-13 20:49:12'),(161,1,'admin','super_admin',NULL,'ویرایش کاربر','user','users','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/1',0,'2026-12-13 20:49:28'),(162,1,'admin','super_admin',NULL,'ورود','auth','user','admin','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-13 21:12:07'),(163,1,'admin','super_admin',NULL,'ویرایش کاربر','user','users','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/1',0,'2026-12-13 21:12:14'),(164,1,'admin','super_admin',2,'ویرایش کاربر','user','users','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/2',0,'2026-12-13 21:12:50'),(165,1,'admin','super_admin',2,'حذف واحد','system','unit','21','klصص','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','DELETE','/api/units/21',0,'2026-12-14 05:44:24'),(166,1,'admin','super_admin',2,'حذف واحد','user','orgs','','','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','DELETE','/api/units/21',0,'2026-12-14 05:44:24'),(167,1,'admin','super_admin',2,'ویرایش واحد','user','orgs','','','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/units/7',0,'2026-12-14 05:44:36'),(168,1,'admin','super_admin',2,'ویرایش کاربر','user','users','','','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/1',0,'2026-12-14 05:44:59'),(169,1,'admin','super_admin',2,'ویرایش کاربر','user','users','','','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/2',0,'2026-12-14 05:45:09'),(170,1,'admin','super_admin',2,'ایجاد کاربر','user','user','shayan','مهندس نرم‌افزار','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/users',0,'2026-12-14 05:49:01'),(171,1,'admin','super_admin',2,'ایجاد کاربر','user','users','','','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/users',0,'2026-12-14 05:49:01'),(172,1,'admin','super_admin',2,'ایجاد کاربر','user','user','sogand','مهندس نرم‌افزار','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/users',0,'2026-12-14 05:50:18'),(173,1,'admin','super_admin',2,'ایجاد کاربر','user','users','','','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/users',0,'2026-12-14 05:50:18'),(174,1,'admin','super_admin',2,'ایجاد کاربر','user','user','taha','مهندس نرم‌افزار','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/users',0,'2026-12-14 05:51:28'),(175,1,'admin','super_admin',2,'ایجاد کاربر','user','users','','','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/users',0,'2026-12-14 05:51:28'),(176,1,'admin','super_admin',2,'ایجاد کاربر','user','user','parsa','مهندس نرم‌افزار','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/users',0,'2026-12-14 05:52:45'),(177,1,'admin','super_admin',2,'ایجاد کاربر','user','users','','','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/users',0,'2026-12-14 05:52:45'),(178,1,'admin','super_admin',2,'ایجاد کاربر','user','user','ariana','مهندس نرم‌افزار','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/users',0,'2026-12-14 05:54:23'),(179,1,'admin','super_admin',2,'ایجاد کاربر','user','users','','','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/users',0,'2026-12-14 05:54:23'),(180,1,'admin','super_admin',2,'حذف سازمان','system','organization','4','sho','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','DELETE','/api/orgs/4',0,'2026-12-14 05:55:25'),(181,1,'admin','super_admin',2,'حذف سازمان','user','orgs','','','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','DELETE','/api/orgs/4',0,'2026-12-14 05:55:25'),(182,1,'admin','super_admin',2,'ویرایش کاربر','user','users','','','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/2',0,'2026-12-14 06:04:18'),(183,1,'admin','super_admin',2,'حذف کاربر','user','user','2','هلیا غفوری','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','DELETE','/api/users/2',0,'2026-12-14 06:04:23'),(184,1,'admin','super_admin',2,'حذف کاربر','user','users','','','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','DELETE','/api/users/2',0,'2026-12-14 06:04:23'),(185,1,'admin','super_admin',2,'ایجاد کاربر','user','user','heliya','مهندس نرم‌افزار','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/users',0,'2026-12-14 06:06:51'),(186,1,'admin','super_admin',2,'ایجاد کاربر','user','users','','','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/users',0,'2026-12-14 06:06:51'),(187,1,'admin','super_admin',2,'ذخیره تنظیمات هوش مصنوعی','system','settings','llm','gpt-4o-mini · https://api.gapgpt.ir/v1','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm',0,'2026-12-14 06:10:47'),(188,1,'admin','super_admin',2,'ذخیره کلید و مدل هوش مصنوعی','system','system','','','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm',0,'2026-12-14 06:10:47'),(189,1,'admin','super_admin',2,'تست اتصال به مدل','system','system','','','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm/test',0,'2026-12-14 06:10:52'),(190,1,'admin','super_admin',2,'اجرای تست سلامت سرویسها','system','system','api_health','3 بررسی','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/api/health/run',0,'2026-12-14 06:11:05'),(191,1,'admin','super_admin',2,'اجرای فوری تست سلامت','system','system','','','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/api/health/run',0,'2026-12-14 06:11:05'),(192,1,'admin','super_admin',2,'اجرای تست سلامت سرویسها','system','system','api_health','3 بررسی','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/api/health/run',0,'2026-12-14 06:11:16'),(193,1,'admin','super_admin',2,'اجرای فوری تست سلامت','system','system','','','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/api/health/run',0,'2026-12-14 06:11:16'),(194,1,'admin','super_admin',2,'تغییر مدل هوش مصنوعی','system','settings','llm','gemini-3.1-flash-lite','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm/set-model',0,'2026-12-14 06:12:24'),(195,1,'admin','super_admin',2,'تغییر مدل هوش مصنوعی','system','system','','','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm/set-model',0,'2026-12-14 06:12:24'),(196,1,'admin','super_admin',2,'تست اتصال به مدل','system','system','','','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/admin/llm/test',0,'2026-12-14 06:12:31'),(197,1,'admin','super_admin',2,'پیشنهاد راهکار ایجنت','agent','agent','','','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/agent/suggest',0,'2026-12-14 06:13:07'),(198,1,'admin','super_admin',2,'ویرایش کاربر','user','users','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/5',0,'2026-12-14 06:15:14'),(199,1,'admin','super_admin',2,'ایجاد پروژه','project','projects','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/projects',0,'2026-12-14 06:16:22'),(200,1,'admin','super_admin',2,'ویرایش واحد','user','orgs','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/units/6',0,'2026-12-14 06:17:05'),(201,1,'admin','super_admin',2,'ایجاد کاربر','user','user','amissenmo','مهندس نرم‌افزار','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/users',0,'2026-12-14 06:18:42'),(202,1,'admin','super_admin',2,'ایجاد کاربر','user','users','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/users',0,'2026-12-14 06:18:42'),(203,1,'admin','super_admin',2,'ویرایش کاربر','user','users','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/9',0,'2026-12-14 06:19:10'),(204,1,'admin','super_admin',2,'تعریف سمت','user','job_title','3','اسکرام مستر','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/job-titles',0,'2026-12-14 06:19:32'),(205,1,'admin','super_admin',2,'تعریف سمت جدید','user','users','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/job-titles',0,'2026-12-14 06:19:32'),(206,1,'admin','super_admin',2,'ویرایش کاربر','user','users','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/9',0,'2026-12-14 06:19:35'),(207,1,'admin','super_admin',2,'ویرایش کاربر','user','users','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/8',0,'2026-12-14 06:20:53'),(208,1,'admin','super_admin',2,'خروج','auth','user','admin','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 06:20:58'),(209,1,'admin','super_admin',2,'خروج','auth','auth','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 06:20:58'),(210,NULL,'','',NULL,'ورود ناموفق','auth','user','09102922003','نام کاربری یا رمز عبور نادرست است.','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 06:21:01'),(211,8,'heliya','developer',2,'ورود','auth','user','heliya','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 06:21:08'),(212,8,'heliya','developer',2,'خروج','auth','user','heliya','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 06:21:22'),(213,8,'heliya','developer',2,'خروج','auth','auth','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 06:21:22'),(214,1,'admin','super_admin',2,'ورود','auth','user','admin','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 06:21:25'),(215,1,'admin','super_admin',2,'ویرایش پروژه','project','projects','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/projects/1',0,'2026-12-14 06:22:07'),(216,1,'admin','super_admin',2,'ویرایش کاربر','user','users','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/9',0,'2026-12-14 06:22:57'),(217,1,'admin','super_admin',2,'خروج','auth','user','admin','','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 06:23:09'),(218,1,'admin','super_admin',2,'خروج','auth','auth','','','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 06:23:09'),(219,1,'admin','super_admin',2,'ویرایش پروژه','project','projects','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/projects/1',0,'2026-12-14 06:23:13'),(220,NULL,'','',NULL,'ورود ناموفق','auth','user','heliya','نام کاربری یا رمز عبور نادرست است.','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 06:23:18'),(221,6,'parsa','developer',2,'ورود','auth','user','parsa','','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 06:23:37'),(222,6,'parsa','developer',2,'خروج','auth','user','parsa','','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 06:24:01'),(223,6,'parsa','developer',2,'خروج','auth','auth','','','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 06:24:01'),(224,1,'admin','super_admin',2,'ورود','auth','user','admin','','89.198.144.197','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 06:24:16'),(225,1,'admin','super_admin',2,'خروج','auth','user','admin','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 06:52:50'),(226,1,'admin','super_admin',2,'خروج','auth','auth','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 06:52:50'),(227,8,'heliya','developer',2,'ورود','auth','user','heliya','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 06:52:58'),(228,8,'heliya','developer',2,'ارسال پیام','ticket','mail','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/mail',0,'2026-12-14 06:53:36'),(229,8,'heliya','developer',2,'خروج','auth','user','heliya','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 06:53:39'),(230,8,'heliya','developer',2,'خروج','auth','auth','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 06:53:39'),(231,1,'admin','super_admin',2,'ورود','auth','user','admin','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 06:53:41'),(232,1,'admin','super_admin',2,'خروج','auth','user','admin','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 06:53:54'),(233,1,'admin','super_admin',2,'خروج','auth','auth','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 06:53:54'),(234,1,'admin','super_admin',2,'ورود','auth','user','admin','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 06:53:57'),(235,1,'admin','super_admin',2,'ویرایش کاربر','user','users','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','PATCH','/api/users/9',0,'2026-12-14 06:54:24'),(236,1,'admin','super_admin',2,'خروج','auth','user','admin','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 06:54:27'),(237,1,'admin','super_admin',2,'خروج','auth','auth','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 06:54:27'),(238,9,'amissenmo','project_manager',2,'ورود','auth','user','amissenmo','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 06:54:40'),(239,9,'amissenmo','project_manager',2,'ارسال پیام','ticket','mail','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/mail',0,'2026-12-14 06:55:01'),(240,9,'amissenmo','project_manager',2,'خروج','auth','user','amissenmo','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 06:55:03'),(241,9,'amissenmo','project_manager',2,'خروج','auth','auth','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 06:55:03'),(242,8,'heliya','developer',2,'ورود','auth','user','heliya','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 06:55:05'),(243,8,'heliya','developer',2,'خروج','auth','user','heliya','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 06:55:14'),(244,8,'heliya','developer',2,'خروج','auth','auth','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 06:55:14'),(245,1,'admin','super_admin',2,'ورود','auth','user','admin','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 06:55:17'),(246,7,'ariana','developer',2,'ورود','auth','user','ariana','','199.204.25.20','Mozilla/5.0 (iPhone; CPU iPhone OS 18_7 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/26.6.1 Mobile/15E148 Safari/604.1','POST','/api/auth/login',0,'2026-12-14 06:55:34'),(247,7,'ariana','developer',2,'ورود','auth','user','ariana','','199.204.25.20','Mozilla/5.0 (iPhone; CPU iPhone OS 18_7 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/26.6.1 Mobile/15E148 Safari/604.1','POST','/api/auth/login',0,'2026-12-14 06:56:11'),(248,7,'ariana','developer',2,'ورود','auth','user','ariana','','199.204.25.20','Mozilla/5.0 (iPhone; CPU iPhone OS 18_7 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/26.6.1 Mobile/15E148 Safari/604.1','POST','/api/auth/login',0,'2026-12-14 06:57:02'),(249,1,'admin','super_admin',2,'ایجاد پروژه','project','projects','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/projects',0,'2026-12-14 07:09:52'),(250,1,'admin','super_admin',2,'حذف پروژه','project','project','JKL','فافاف','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','DELETE','/api/projects/2',0,'2026-12-14 08:31:40'),(251,1,'admin','super_admin',2,'حذف پروژه','project','projects','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','DELETE','/api/projects/2',0,'2026-12-14 08:31:40'),(252,1,'admin','super_admin',2,'ایجاد تسک','task','task','RAG-1','جستجوی اسناد','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks',0,'2026-12-14 08:33:18'),(253,1,'admin','super_admin',2,'تعریف تسک یا زیرتسک','task','tasks','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks',0,'2026-12-14 08:33:18'),(254,1,'admin','super_admin',2,'خروج','auth','user','admin','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 08:33:30'),(255,1,'admin','super_admin',2,'خروج','auth','auth','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 08:33:30'),(256,8,'heliya','developer',2,'ورود','auth','user','heliya','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 08:33:34'),(257,8,'heliya','developer',2,'تغییر وضعیت تسک','task','task','RAG-1','آماده انجام → در حال انجام','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-1/status',0,'2026-12-14 08:35:18'),(258,8,'heliya','developer',2,'تغییر وضعیت تسک','task','tasks','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-1/status',0,'2026-12-14 08:35:18'),(259,8,'heliya','developer',2,'ثبت نظر روی تسک','task','tasks','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-3/comments',0,'2026-12-14 08:37:10'),(260,8,'heliya','developer',2,'تغییر وضعیت تسک','task','task','RAG-1','در حال انجام → آماده انجام','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-1/status',0,'2026-12-14 08:37:35'),(261,8,'heliya','developer',2,'تغییر وضعیت تسک','task','tasks','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-1/status',0,'2026-12-14 08:37:35'),(262,8,'heliya','developer',2,'تغییر وضعیت تسک','task','task','RAG-1','آماده انجام → در حال انجام','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-1/status',0,'2026-12-14 08:37:39'),(263,8,'heliya','developer',2,'تغییر وضعیت تسک','task','tasks','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-1/status',0,'2026-12-14 08:37:39'),(264,8,'heliya','developer',2,'تغییر وضعیت تسک','task','task','RAG-1','در حال انجام → بازبینی','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-1/status',0,'2026-12-14 08:37:41'),(265,8,'heliya','developer',2,'تغییر وضعیت تسک','task','tasks','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-1/status',0,'2026-12-14 08:37:41'),(266,8,'heliya','developer',2,'خروج','auth','user','heliya','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 08:37:47'),(267,8,'heliya','developer',2,'خروج','auth','auth','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 08:37:47'),(268,1,'admin','super_admin',2,'ورود','auth','user','admin','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 08:37:50'),(269,1,'admin','super_admin',2,'تغییر وضعیت تسک','task','task','RAG-3','آماده انجام → انجام‌شده','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-3/status',0,'2026-12-14 08:38:57'),(270,1,'admin','super_admin',2,'تغییر وضعیت تسک','task','tasks','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-3/status',0,'2026-12-14 08:38:57'),(271,1,'admin','super_admin',2,'تغییر وضعیت تسک','task','task','RAG-2','آماده انجام → انجام‌شده','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-2/status',0,'2026-12-14 08:39:13'),(272,1,'admin','super_admin',2,'تغییر وضعیت تسک','task','tasks','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-2/status',0,'2026-12-14 08:39:13'),(273,1,'admin','super_admin',2,'تغییر وضعیت تسک','task','task','RAG-1','بازبینی → رد شده','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-1/status',0,'2026-12-14 08:39:24'),(274,1,'admin','super_admin',2,'تغییر وضعیت تسک','task','tasks','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-1/status',0,'2026-12-14 08:39:24'),(275,1,'admin','super_admin',2,'خروج','auth','user','admin','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 08:39:31'),(276,1,'admin','super_admin',2,'خروج','auth','auth','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 08:39:31'),(277,8,'heliya','developer',2,'ورود','auth','user','heliya','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 08:39:34'),(278,8,'heliya','developer',2,'بارگذاری فایل','task','task','RAG-1','4f6c0e6e393bf26299cc2f72f322fecc.png','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-1/attachments',0,'2026-12-14 08:40:33'),(279,8,'heliya','developer',2,'بارگذاری فایل پیوست','task','tasks','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-1/attachments',0,'2026-12-14 08:40:33'),(280,8,'heliya','developer',2,'خروج','auth','user','heliya','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 08:40:45'),(281,8,'heliya','developer',2,'خروج','auth','auth','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 08:40:45'),(282,1,'admin','super_admin',2,'ورود','auth','user','admin','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 08:40:47'),(283,1,'admin','super_admin',2,'خروج','auth','user','admin','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 08:41:20'),(284,1,'admin','super_admin',2,'خروج','auth','auth','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 08:41:20'),(285,8,'heliya','developer',2,'ورود','auth','user','heliya','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 08:41:26'),(286,8,'heliya','developer',2,'بارگذاری فایل','task','task','RAG-1','3.png','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-1/attachments',0,'2026-12-14 08:43:52'),(287,8,'heliya','developer',2,'بارگذاری فایل پیوست','task','tasks','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-1/attachments',0,'2026-12-14 08:43:52'),(288,8,'heliya','developer',2,'بارگذاری فایل','task','task','RAG-1','3.png','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-1/attachments',0,'2026-12-14 08:44:09'),(289,8,'heliya','developer',2,'بارگذاری فایل پیوست','task','tasks','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-1/attachments',0,'2026-12-14 08:44:09'),(290,8,'heliya','developer',2,'بارگذاری فایل','task','task','RAG-1','4f6c0e6e393bf26299cc2f72f322fecc.png','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-1/attachments',0,'2026-12-14 08:44:39'),(291,8,'heliya','developer',2,'بارگذاری فایل پیوست','task','tasks','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-1/attachments',0,'2026-12-14 08:44:39'),(292,8,'heliya','developer',2,'خروج','auth','user','heliya','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 08:44:49'),(293,8,'heliya','developer',2,'خروج','auth','auth','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 08:44:49'),(294,1,'admin','super_admin',2,'ورود','auth','user','admin','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 08:44:52'),(295,1,'admin','super_admin',2,'اطلاع‌رسانی به مدیریت','review','followups','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/followups',0,'2026-12-14 08:47:54'),(296,1,'admin','super_admin',2,'خروج','auth','user','admin','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 08:48:00'),(297,1,'admin','super_admin',2,'خروج','auth','auth','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 08:48:00'),(298,9,'amissenmo','project_manager',2,'ورود','auth','user','amissenmo','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 08:48:03'),(299,9,'amissenmo','project_manager',2,'خروج','auth','user','amissenmo','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 08:49:13'),(300,9,'amissenmo','project_manager',2,'خروج','auth','auth','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 08:49:13'),(301,9,'amissenmo','project_manager',2,'ورود','auth','user','amissenmo','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 08:49:40'),(302,9,'amissenmo','project_manager',2,'بارگذاری فایل','task','task','RAG-3','12.png','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-3/attachments',0,'2026-12-14 08:53:23'),(303,9,'amissenmo','project_manager',2,'بارگذاری فایل پیوست','task','tasks','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-3/attachments',0,'2026-12-14 08:53:23'),(304,9,'amissenmo','project_manager',2,'خروج','auth','user','amissenmo','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 08:54:05'),(305,9,'amissenmo','project_manager',2,'خروج','auth','auth','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 08:54:05'),(306,1,'admin','super_admin',2,'ورود','auth','user','admin','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 08:54:08'),(307,1,'admin','super_admin',2,'پیشنهاد راهکار ایجنت','agent','agent','','','5.116.202.103','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/agent/suggest',0,'2026-12-14 08:57:11'),(308,1,'admin','super_admin',2,'تغییر وضعیت تسک','task','task','RAG-1','رد شده → انجام‌شده','5.116.202.103','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-1/status',0,'2026-12-14 08:59:30'),(309,NULL,'','',NULL,'امتیازدهی تسک','task','task','RAG-1','3 امتیاز به هلیا غفوری','5.116.202.103','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-1/status',0,'2026-12-14 08:59:30'),(310,1,'admin','super_admin',2,'تغییر وضعیت تسک','task','tasks','','','5.116.202.103','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-1/status',0,'2026-12-14 08:59:30'),(311,1,'admin','super_admin',2,'ورود','auth','user','admin','','5.116.202.103','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 10:32:12'),(312,1,'admin','super_admin',2,'خروج','auth','user','admin','','5.116.202.103','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 10:32:18'),(313,1,'admin','super_admin',2,'خروج','auth','auth','','','5.116.202.103','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 10:32:18'),(314,8,'heliya','developer',2,'ورود','auth','user','heliya','','5.116.202.103','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 10:32:40'),(315,8,'heliya','developer',2,'خروج','auth','user','heliya','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 10:36:30'),(316,8,'heliya','developer',2,'خروج','auth','auth','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 10:36:30'),(317,1,'admin','super_admin',2,'ورود','auth','user','admin','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 10:36:34'),(318,1,'admin','super_admin',2,'ایجاد تسک','task','task','RAG-4','test','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks',0,'2026-12-14 10:37:11'),(319,1,'admin','super_admin',2,'تعریف تسک یا زیرتسک','task','tasks','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks',0,'2026-12-14 10:37:11'),(320,1,'admin','super_admin',2,'خروج','auth','user','admin','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 10:37:17'),(321,1,'admin','super_admin',2,'خروج','auth','auth','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 10:37:17'),(322,8,'heliya','developer',2,'ورود','auth','user','heliya','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 10:37:26'),(323,8,'heliya','developer',2,'تغییر وضعیت تسک','task','task','RAG-4','آماده انجام → در حال انجام','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-4/status',0,'2026-12-14 10:38:26'),(324,8,'heliya','developer',2,'تغییر وضعیت تسک','task','tasks','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-4/status',0,'2026-12-14 10:38:26'),(325,8,'heliya','developer',2,'تغییر وضعیت تسک','task','task','RAG-4','در حال انجام → بازبینی','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-4/status',0,'2026-12-14 10:39:49'),(326,8,'heliya','developer',2,'تغییر وضعیت تسک','task','tasks','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-4/status',0,'2026-12-14 10:39:49'),(327,8,'heliya','developer',2,'تغییر وضعیت تسک','task','task','RAG-4','بازبینی → در حال انجام','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-4/status',0,'2026-12-14 10:40:05'),(328,8,'heliya','developer',2,'تغییر وضعیت تسک','task','tasks','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-4/status',0,'2026-12-14 10:40:05'),(329,8,'heliya','developer',2,'خروج','auth','user','heliya','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 10:40:15'),(330,8,'heliya','developer',2,'خروج','auth','auth','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 10:40:15'),(331,1,'admin','super_admin',2,'ورود','auth','user','admin','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 10:40:18'),(332,1,'admin','super_admin',2,'تخلیه کامل تسک','task','task','RAG-5','1 — 0 زیرتسک، 0 فایل حذف شد','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','DELETE','/api/tasks/RAG-5',0,'2026-12-14 10:40:47'),(333,1,'admin','super_admin',2,'حذف / تخلیه کامل تسک','task','tasks','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','DELETE','/api/tasks/RAG-5',0,'2026-12-14 10:40:47'),(334,1,'admin','super_admin',2,'تخلیه کامل تسک','task','task','RAG-6','2 — 0 زیرتسک، 0 فایل حذف شد','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','DELETE','/api/tasks/RAG-6',0,'2026-12-14 10:40:56'),(335,1,'admin','super_admin',2,'حذف / تخلیه کامل تسک','task','tasks','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','DELETE','/api/tasks/RAG-6',0,'2026-12-14 10:40:56'),(336,1,'admin','super_admin',2,'تخلیه کامل تسک','task','task','RAG-4','test — 0 زیرتسک، 0 فایل حذف شد','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','DELETE','/api/tasks/RAG-4',0,'2026-12-14 10:41:00'),(337,1,'admin','super_admin',2,'حذف / تخلیه کامل تسک','task','tasks','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','DELETE','/api/tasks/RAG-4',0,'2026-12-14 10:41:00'),(338,1,'admin','super_admin',2,'خروج','auth','user','admin','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 10:41:02'),(339,1,'admin','super_admin',2,'خروج','auth','auth','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 10:41:02'),(340,8,'heliya','developer',2,'ورود','auth','user','heliya','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 10:41:06'),(341,8,'heliya','developer',2,'خروج','auth','user','heliya','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 10:42:58'),(342,8,'heliya','developer',2,'خروج','auth','auth','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 10:42:58'),(343,1,'admin','super_admin',2,'ورود','auth','user','admin','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 10:43:01'),(344,1,'admin','super_admin',2,'ایجاد تسک','task','task','RAG-7','تستی','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks',0,'2026-12-14 10:43:29'),(345,1,'admin','super_admin',2,'تعریف تسک یا زیرتسک','task','tasks','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks',0,'2026-12-14 10:43:29'),(346,1,'admin','super_admin',2,'خروج','auth','user','admin','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 10:43:45'),(347,1,'admin','super_admin',2,'خروج','auth','auth','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 10:43:45'),(348,8,'heliya','developer',2,'ورود','auth','user','heliya','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 10:43:48'),(349,8,'heliya','developer',2,'تغییر وضعیت تسک','task','task','RAG-7','آماده انجام → در حال انجام','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-7/status',0,'2026-12-14 10:44:04'),(350,8,'heliya','developer',2,'تغییر وضعیت تسک','task','tasks','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-7/status',0,'2026-12-14 10:44:04'),(351,8,'heliya','developer',2,'تغییر وضعیت تسک','task','task','RAG-7','در حال انجام → بازبینی','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-7/status',0,'2026-12-14 10:44:38'),(352,8,'heliya','developer',2,'تغییر وضعیت تسک','task','tasks','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-7/status',0,'2026-12-14 10:44:38'),(353,8,'heliya','developer',2,'خروج','auth','user','heliya','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 10:44:44'),(354,8,'heliya','developer',2,'خروج','auth','auth','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 10:44:44'),(355,1,'admin','super_admin',2,'ورود','auth','user','admin','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 10:44:46'),(356,1,'admin','super_admin',2,'تغییر وضعیت تسک','task','task','RAG-9','آماده انجام → انجام‌شده','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-9/status',0,'2026-12-14 10:44:55'),(357,1,'admin','super_admin',2,'تغییر وضعیت تسک','task','tasks','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-9/status',0,'2026-12-14 10:44:55'),(358,1,'admin','super_admin',2,'تغییر وضعیت تسک','task','task','RAG-8','آماده انجام → انجام‌شده','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-8/status',0,'2026-12-14 10:45:05'),(359,1,'admin','super_admin',2,'تغییر وضعیت تسک','task','tasks','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-8/status',0,'2026-12-14 10:45:05'),(360,1,'admin','super_admin',2,'تغییر وضعیت تسک','task','task','RAG-7','بازبینی → انجام‌شده','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-7/status',0,'2026-12-14 10:45:13'),(361,NULL,'','',NULL,'امتیازدهی تسک','task','task','RAG-7','1 امتیاز به هلیا غفوری','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-7/status',0,'2026-12-14 10:45:13'),(362,1,'admin','super_admin',2,'تغییر وضعیت تسک','task','tasks','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/tasks/RAG-7/status',0,'2026-12-14 10:45:13'),(363,1,'admin','super_admin',2,'خروج','auth','user','admin','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 10:45:31'),(364,1,'admin','super_admin',2,'خروج','auth','auth','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 10:45:31'),(365,8,'heliya','developer',2,'ورود','auth','user','heliya','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 10:45:33'),(366,8,'heliya','developer',2,'خروج','auth','user','heliya','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 10:52:32'),(367,8,'heliya','developer',2,'خروج','auth','auth','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 10:52:32'),(368,NULL,'','',NULL,'ورود ناموفق','auth','user','amissenmo','نام کاربری یا رمز عبور نادرست است.','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 10:52:59'),(369,1,'admin','super_admin',2,'خروج','auth','user','admin','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 10:53:14'),(370,1,'admin','super_admin',2,'خروج','auth','auth','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 10:53:14'),(371,NULL,'','',NULL,'ورود ناموفق','auth','user','amissenmo','نام کاربری یا رمز عبور نادرست است.','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 10:53:25'),(372,9,'amissenmo','project_manager',2,'ورود','auth','user','amissenmo','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 10:53:36'),(373,3,'shayan','developer',2,'ورود','auth','user','shayan','','199.204.27.10','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 10:57:09'),(374,9,'amissenmo','project_manager',2,'خروج','auth','user','amissenmo','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 10:57:37'),(375,9,'amissenmo','project_manager',2,'خروج','auth','auth','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 10:57:37'),(376,8,'heliya','developer',2,'ورود','auth','user','heliya','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 10:57:39'),(377,8,'heliya','developer',2,'خروج','auth','user','heliya','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 11:02:17'),(378,8,'heliya','developer',2,'خروج','auth','auth','','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/logout',0,'2026-12-14 11:02:17'),(379,1,'admin','super_admin',2,'ورود','auth','user','admin','','5.117.137.187','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 11:02:20'),(380,NULL,'','',NULL,'ورود ناموفق','auth','user','admin','نام کاربری یا رمز عبور نادرست است.','5.52.160.18','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 12:50:59'),(381,1,'admin','super_admin',2,'ورود','auth','user','admin','','5.52.160.18','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 12:51:11'),(382,1,'admin','super_admin',2,'ورود','auth','user','admin','','5.52.160.18','Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36','POST','/api/auth/login',0,'2026-12-14 12:52:42');
/*!40000 ALTER TABLE `audit_logs` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `code_reviews`
--

DROP TABLE IF EXISTS `code_reviews`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `code_reviews` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `org_id` bigint NOT NULL,
  `project_id` bigint DEFAULT NULL,
  `task_id` bigint DEFAULT NULL,
  `submitter_id` bigint DEFAULT NULL,
  `title` varchar(255) NOT NULL,
  `repo_url` varchar(255) NOT NULL DEFAULT '',
  `branch` varchar(255) NOT NULL DEFAULT '',
  `commit_ref` varchar(255) NOT NULL DEFAULT '',
  `description` mediumtext NOT NULL DEFAULT (_utf8mb4''),
  `status` varchar(255) NOT NULL DEFAULT 'pending',
  `score` int DEFAULT NULL,
  `reviewer_id` bigint DEFAULT NULL,
  `review_note` mediumtext NOT NULL DEFAULT (_utf8mb4''),
  `reviewed_at` datetime DEFAULT NULL,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `fk_code_reviews_project_id` (`project_id`),
  KEY `fk_code_reviews_task_id` (`task_id`),
  KEY `fk_code_reviews_submitter_id` (`submitter_id`),
  KEY `fk_code_reviews_reviewer_id` (`reviewer_id`),
  KEY `code_reviews_org` (`org_id`,`status`,`created_at` DESC),
  CONSTRAINT `fk_code_reviews_org_id` FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_code_reviews_project_id` FOREIGN KEY (`project_id`) REFERENCES `projects` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_code_reviews_reviewer_id` FOREIGN KEY (`reviewer_id`) REFERENCES `users` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_code_reviews_submitter_id` FOREIGN KEY (`submitter_id`) REFERENCES `users` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_code_reviews_task_id` FOREIGN KEY (`task_id`) REFERENCES `tasks` (`id`) ON DELETE SET NULL,
  CONSTRAINT `code_reviews_chk_1` CHECK ((`score` between 1 and 5))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `code_reviews`
--

LOCK TABLES `code_reviews` WRITE;
/*!40000 ALTER TABLE `code_reviews` DISABLE KEYS */;
/*!40000 ALTER TABLE `code_reviews` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `followup_notes`
--

DROP TABLE IF EXISTS `followup_notes`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `followup_notes` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `followup_id` bigint NOT NULL,
  `author_id` bigint DEFAULT NULL,
  `body` mediumtext NOT NULL,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `fk_followup_notes_followup_id` (`followup_id`),
  KEY `fk_followup_notes_author_id` (`author_id`),
  CONSTRAINT `fk_followup_notes_author_id` FOREIGN KEY (`author_id`) REFERENCES `users` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_followup_notes_followup_id` FOREIGN KEY (`followup_id`) REFERENCES `followups` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `followup_notes`
--

LOCK TABLES `followup_notes` WRITE;
/*!40000 ALTER TABLE `followup_notes` DISABLE KEYS */;
/*!40000 ALTER TABLE `followup_notes` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `followups`
--

DROP TABLE IF EXISTS `followups`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `followups` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `org_id` bigint NOT NULL,
  `title` varchar(255) NOT NULL,
  `body` mediumtext NOT NULL DEFAULT (_utf8mb4''),
  `severity` varchar(255) NOT NULL DEFAULT 'normal',
  `status` varchar(255) NOT NULL DEFAULT 'open',
  `created_by` bigint DEFAULT NULL,
  `assigned_to` bigint DEFAULT NULL,
  `task_id` bigint DEFAULT NULL,
  `ticket_id` bigint DEFAULT NULL,
  `due_date` date DEFAULT NULL,
  `resolved_at` datetime DEFAULT NULL,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `fk_followups_created_by` (`created_by`),
  KEY `fk_followups_assigned_to` (`assigned_to`),
  KEY `fk_followups_task_id` (`task_id`),
  KEY `fk_followups_ticket_id` (`ticket_id`),
  KEY `followups_org` (`org_id`,`status`,`created_at` DESC),
  CONSTRAINT `fk_followups_assigned_to` FOREIGN KEY (`assigned_to`) REFERENCES `users` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_followups_created_by` FOREIGN KEY (`created_by`) REFERENCES `users` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_followups_org_id` FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_followups_task_id` FOREIGN KEY (`task_id`) REFERENCES `tasks` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_followups_ticket_id` FOREIGN KEY (`ticket_id`) REFERENCES `tickets` (`id`) ON DELETE SET NULL
) ENGINE=InnoDB AUTO_INCREMENT=2 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `followups`
--

LOCK TABLES `followups` WRITE;
/*!40000 ALTER TABLE `followups` DISABLE KEYS */;
INSERT INTO `followups` VALUES (1,2,'جستجوی اسناد','peygiri','high','open',1,9,1,NULL,NULL,NULL,'2026-12-14 08:47:54');
/*!40000 ALTER TABLE `followups` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `job_titles`
--

DROP TABLE IF EXISTS `job_titles`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `job_titles` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `name` varchar(255) NOT NULL,
  `org_id` bigint DEFAULT NULL,
  `created_by` bigint DEFAULT NULL,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `name` (`name`),
  KEY `fk_job_titles_org_id` (`org_id`),
  KEY `fk_job_titles_created_by` (`created_by`),
  CONSTRAINT `fk_job_titles_created_by` FOREIGN KEY (`created_by`) REFERENCES `users` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_job_titles_org_id` FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB AUTO_INCREMENT=4 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `job_titles`
--

LOCK TABLES `job_titles` WRITE;
/*!40000 ALTER TABLE `job_titles` DISABLE KEYS */;
INSERT INTO `job_titles` VALUES (1,'ادمین',NULL,1,'2026-12-13 06:29:57'),(2,'کارآموز',NULL,1,'2026-12-13 07:11:04'),(3,'اسکرام مستر',2,1,'2026-12-14 06:19:32');
/*!40000 ALTER TABLE `job_titles` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `knowledge`
--

DROP TABLE IF EXISTS `knowledge`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `knowledge` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `org_id` bigint DEFAULT NULL,
  `title` varchar(255) NOT NULL,
  `problem` mediumtext NOT NULL DEFAULT (_utf8mb4''),
  `solution` mediumtext NOT NULL,
  `category` varchar(255) NOT NULL DEFAULT '',
  `source_type` varchar(255) NOT NULL DEFAULT 'manual',
  `source_id` bigint DEFAULT NULL,
  `source_unique` bigint GENERATED ALWAYS AS ((case when (`source_type` in (_utf8mb4'task',_utf8mb4'ticket')) then `source_id` else NULL end)) STORED,
  `author_id` bigint DEFAULT NULL,
  `likes` int NOT NULL DEFAULT '0',
  `dislikes` int NOT NULL DEFAULT '0',
  `uses` int NOT NULL DEFAULT '0',
  `active` tinyint(1) NOT NULL DEFAULT '1',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `search_text` mediumtext NOT NULL DEFAULT (_utf8mb4''),
  PRIMARY KEY (`id`),
  UNIQUE KEY `knowledge_source` (`source_type`,`source_unique`),
  KEY `fk_knowledge_author_id` (`author_id`),
  KEY `knowledge_org` (`org_id`,`active`),
  CONSTRAINT `fk_knowledge_author_id` FOREIGN KEY (`author_id`) REFERENCES `users` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_knowledge_org_id` FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `knowledge`
--

LOCK TABLES `knowledge` WRITE;
/*!40000 ALTER TABLE `knowledge` DISABLE KEYS */;
/*!40000 ALTER TABLE `knowledge` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `letters`
--

DROP TABLE IF EXISTS `letters`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `letters` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `org_id` bigint NOT NULL,
  `number` varchar(255) NOT NULL,
  `title` varchar(255) NOT NULL,
  `body` mediumtext NOT NULL,
  `kind` varchar(255) NOT NULL DEFAULT 'internal',
  `from_id` bigint DEFAULT NULL,
  `reviewer_id` bigint DEFAULT NULL,
  `status` varchar(255) NOT NULL DEFAULT 'submitted',
  `review_note` mediumtext NOT NULL DEFAULT (_utf8mb4''),
  `reviewed_at` datetime DEFAULT NULL,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `number` (`number`),
  KEY `fk_letters_from_id` (`from_id`),
  KEY `fk_letters_reviewer_id` (`reviewer_id`),
  KEY `letters_org` (`org_id`,`status`,`created_at` DESC),
  CONSTRAINT `fk_letters_from_id` FOREIGN KEY (`from_id`) REFERENCES `users` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_letters_org_id` FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_letters_reviewer_id` FOREIGN KEY (`reviewer_id`) REFERENCES `users` (`id`) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `letters`
--

LOCK TABLES `letters` WRITE;
/*!40000 ALTER TABLE `letters` DISABLE KEYS */;
/*!40000 ALTER TABLE `letters` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `mails`
--

DROP TABLE IF EXISTS `mails`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `mails` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `org_id` bigint DEFAULT NULL,
  `from_id` bigint DEFAULT NULL,
  `to_id` bigint DEFAULT NULL,
  `subject` varchar(255) NOT NULL,
  `body` mediumtext NOT NULL,
  `parent_id` bigint DEFAULT NULL,
  `ticket_id` bigint DEFAULT NULL,
  `read_at` datetime DEFAULT NULL,
  `archived_by_sender` tinyint(1) NOT NULL DEFAULT '0',
  `archived_by_recipient` tinyint(1) NOT NULL DEFAULT '0',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `fk_mails_org_id` (`org_id`),
  KEY `fk_mails_parent_id` (`parent_id`),
  KEY `fk_mails_ticket_id` (`ticket_id`),
  KEY `mails_to` (`to_id`,`created_at` DESC),
  KEY `mails_from` (`from_id`,`created_at` DESC),
  CONSTRAINT `fk_mails_from_id` FOREIGN KEY (`from_id`) REFERENCES `users` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_mails_org_id` FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_mails_parent_id` FOREIGN KEY (`parent_id`) REFERENCES `mails` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_mails_ticket_id` FOREIGN KEY (`ticket_id`) REFERENCES `tickets` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_mails_to_id` FOREIGN KEY (`to_id`) REFERENCES `users` (`id`) ON DELETE SET NULL
) ENGINE=InnoDB AUTO_INCREMENT=3 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `mails`
--

LOCK TABLES `mails` WRITE;
/*!40000 ALTER TABLE `mails` DISABLE KEYS */;
INSERT INTO `mails` VALUES (1,2,8,9,'مشکل در اپلود','مشکل در بخش گفتگو می باشد',NULL,NULL,'2026-12-14 06:54:48',0,0,'2026-12-14 06:53:36'),(2,2,9,8,'پاسخ: مشکل در اپلود','ok',1,NULL,'2026-12-14 06:55:08',0,0,'2026-12-14 06:55:01');
/*!40000 ALTER TABLE `mails` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `notifications`
--

DROP TABLE IF EXISTS `notifications`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `notifications` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `user_id` bigint NOT NULL,
  `text` mediumtext NOT NULL,
  `link` varchar(255) NOT NULL DEFAULT '',
  `read_at` datetime DEFAULT NULL,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `notifications_user` (`user_id`,`created_at` DESC),
  KEY `notifications_unread` (`user_id`),
  CONSTRAINT `fk_notifications_user_id` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB AUTO_INCREMENT=26 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `notifications`
--

LOCK TABLES `notifications` WRITE;
/*!40000 ALTER TABLE `notifications` DISABLE KEYS */;
INSERT INTO `notifications` VALUES (1,9,'پیام جدید از هلیا غفوری: مشکل در اپلود','/mail/1','2026-12-14 08:48:34','2026-12-14 06:53:36'),(2,8,'پیام جدید از امیر حسین مرادی: پاسخ: مشکل در اپلود','/mail/2','2026-12-14 10:38:05','2026-12-14 06:55:01'),(3,9,'شما مدیر پروژه «فافاف» شدید.','/projects/2','2026-12-14 08:48:39','2026-12-14 07:09:52'),(4,8,'تسک RAG-1 به شما ارجاع شد: جستجوی اسناد','/tasks/RAG-1','2026-12-14 10:38:05','2026-12-14 08:33:18'),(5,1,'وضعیت RAG-1 به «در حال انجام» تغییر کرد','/tasks/RAG-1','2026-12-14 09:00:43','2026-12-14 08:35:18'),(6,1,'هلیا غفوری در RAG-3 به شما اشاره کرد','/tasks/RAG-3','2026-12-14 08:38:28','2026-12-14 08:37:10'),(7,1,'وضعیت RAG-1 به «آماده انجام» تغییر کرد','/tasks/RAG-1','2026-12-14 09:00:43','2026-12-14 08:37:35'),(8,1,'وضعیت RAG-1 به «در حال انجام» تغییر کرد','/tasks/RAG-1','2026-12-14 09:00:43','2026-12-14 08:37:39'),(9,1,'وضعیت RAG-1 به «بازبینی» تغییر کرد','/tasks/RAG-1','2026-12-14 09:00:43','2026-12-14 08:37:41'),(10,8,'وضعیت RAG-1 به «رد شده» تغییر کرد','/tasks/RAG-1','2026-12-14 08:39:42','2026-12-14 08:39:24'),(11,8,'وضعیت RAG-1 به «رد شده» تغییر کرد','/tasks/RAG-1','2026-12-14 10:38:05','2026-12-14 08:39:24'),(12,9,'اطلاع‌رسانی مهم از مدیر ارشد پلتفرم: جستجوی اسناد','/followups','2026-12-14 08:48:07','2026-12-14 08:47:54'),(13,8,'وضعیت RAG-1 به «انجام‌شده» تغییر کرد','/tasks/RAG-1','2026-12-14 10:38:05','2026-12-14 08:59:30'),(14,8,'وضعیت RAG-1 به «انجام‌شده» تغییر کرد','/tasks/RAG-1','2026-12-14 10:38:05','2026-12-14 08:59:30'),(15,8,'برای تکمیل تسک RAG-1، 3 امتیاز عملکرد دریافت کردید','/points','2026-12-14 10:38:05','2026-12-14 08:59:30'),(16,8,'تسک RAG-4 به شما ارجاع شد: test','/tasks/RAG-4','2026-12-14 10:37:52','2026-12-14 10:37:11'),(17,1,'وضعیت RAG-4 به «در حال انجام» تغییر کرد','/tasks/RAG-4',NULL,'2026-12-14 10:38:26'),(18,1,'وضعیت RAG-4 به «بازبینی» تغییر کرد','/tasks/RAG-4',NULL,'2026-12-14 10:39:49'),(19,1,'وضعیت RAG-4 به «در حال انجام» تغییر کرد','/tasks/RAG-4',NULL,'2026-12-14 10:40:05'),(20,8,'تسک RAG-7 به شما ارجاع شد: تستی','/tasks/RAG-7',NULL,'2026-12-14 10:43:29'),(21,1,'وضعیت RAG-7 به «در حال انجام» تغییر کرد','/tasks/RAG-7',NULL,'2026-12-14 10:44:04'),(22,1,'وضعیت RAG-7 به «بازبینی» تغییر کرد','/tasks/RAG-7',NULL,'2026-12-14 10:44:38'),(23,8,'وضعیت RAG-7 به «انجام‌شده» تغییر کرد','/tasks/RAG-7',NULL,'2026-12-14 10:45:13'),(24,8,'وضعیت RAG-7 به «انجام‌شده» تغییر کرد','/tasks/RAG-7',NULL,'2026-12-14 10:45:13'),(25,8,'برای تکمیل تسک RAG-7، 1 امتیاز عملکرد دریافت کردید','/points',NULL,'2026-12-14 10:45:13');
/*!40000 ALTER TABLE `notifications` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `organizations`
--

DROP TABLE IF EXISTS `organizations`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `organizations` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `name` varchar(255) NOT NULL,
  `seat_limit` int NOT NULL DEFAULT '50',
  `active` tinyint(1) NOT NULL DEFAULT '1',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `name` (`name`),
  CONSTRAINT `organizations_chk_1` CHECK ((`seat_limit` > 0))
) ENGINE=InnoDB AUTO_INCREMENT=5 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `organizations`
--

LOCK TABLES `organizations` WRITE;
/*!40000 ALTER TABLE `organizations` DISABLE KEYS */;
INSERT INTO `organizations` VALUES (2,'NEXTRON',50,1,'2026-12-13 10:30:35');
/*!40000 ALTER TABLE `organizations` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `payments`
--

DROP TABLE IF EXISTS `payments`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `payments` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `org_id` bigint NOT NULL,
  `customer_id` bigint DEFAULT NULL,
  `project_id` bigint DEFAULT NULL,
  `amount` bigint NOT NULL,
  `method` varchar(255) NOT NULL DEFAULT 'transfer',
  `ref_no` varchar(255) NOT NULL DEFAULT '',
  `paid_on` date NOT NULL,
  `status` varchar(255) NOT NULL DEFAULT 'pending',
  `note` mediumtext NOT NULL DEFAULT (_utf8mb4''),
  `recorded_by` bigint DEFAULT NULL,
  `confirmed_by` bigint DEFAULT NULL,
  `confirmed_at` datetime DEFAULT NULL,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `fk_payments_project_id` (`project_id`),
  KEY `fk_payments_recorded_by` (`recorded_by`),
  KEY `fk_payments_confirmed_by` (`confirmed_by`),
  KEY `payments_org` (`org_id`,`paid_on` DESC),
  KEY `payments_customer` (`customer_id`,`paid_on` DESC),
  CONSTRAINT `fk_payments_confirmed_by` FOREIGN KEY (`confirmed_by`) REFERENCES `users` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_payments_customer_id` FOREIGN KEY (`customer_id`) REFERENCES `users` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_payments_org_id` FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_payments_project_id` FOREIGN KEY (`project_id`) REFERENCES `projects` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_payments_recorded_by` FOREIGN KEY (`recorded_by`) REFERENCES `users` (`id`) ON DELETE SET NULL,
  CONSTRAINT `payments_chk_1` CHECK ((`amount` > 0))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `payments`
--

LOCK TABLES `payments` WRITE;
/*!40000 ALTER TABLE `payments` DISABLE KEYS */;
/*!40000 ALTER TABLE `payments` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `projects`
--

DROP TABLE IF EXISTS `projects`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `projects` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `org_id` bigint NOT NULL,
  `unit_id` bigint DEFAULT NULL,
  `key` varchar(255) NOT NULL,
  `name` varchar(255) NOT NULL,
  `description` mediumtext NOT NULL DEFAULT (_utf8mb4''),
  `methodology` varchar(255) NOT NULL DEFAULT 'scrum',
  `status` varchar(255) NOT NULL DEFAULT 'active',
  `manager_id` bigint DEFAULT NULL,
  `customer_id` bigint DEFAULT NULL,
  `repo_url` varchar(255) NOT NULL DEFAULT '',
  `budget` bigint NOT NULL DEFAULT '0',
  `start_date` date DEFAULT NULL,
  `end_date` date DEFAULT NULL,
  `task_counter` int NOT NULL DEFAULT '0',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `key` (`key`),
  KEY `fk_projects_unit_id` (`unit_id`),
  KEY `fk_projects_manager_id` (`manager_id`),
  KEY `fk_projects_customer_id` (`customer_id`),
  KEY `projects_org` (`org_id`,`status`),
  CONSTRAINT `fk_projects_customer_id` FOREIGN KEY (`customer_id`) REFERENCES `users` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_projects_manager_id` FOREIGN KEY (`manager_id`) REFERENCES `users` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_projects_org_id` FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_projects_unit_id` FOREIGN KEY (`unit_id`) REFERENCES `units` (`id`) ON DELETE SET NULL
) ENGINE=InnoDB AUTO_INCREMENT=3 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `projects`
--

LOCK TABLES `projects` WRITE;
/*!40000 ALTER TABLE `projects` DISABLE KEYS */;
INSERT INTO `projects` VALUES (1,2,NULL,'RAG','جستجوی اسناد','','scrum','active',9,NULL,'',0,'2026-12-12','2026-12-18',9,'2026-12-14 06:16:22');
/*!40000 ALTER TABLE `projects` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `satisfaction`
--

DROP TABLE IF EXISTS `satisfaction`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `satisfaction` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `org_id` bigint NOT NULL,
  `customer_id` bigint DEFAULT NULL,
  `target_type` varchar(255) NOT NULL,
  `target_id` bigint NOT NULL,
  `staff_id` bigint DEFAULT NULL,
  `score` int NOT NULL,
  `comment` mediumtext NOT NULL DEFAULT (_utf8mb4''),
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `customer_id` (`customer_id`,`target_type`,`target_id`),
  KEY `satisfaction_org` (`org_id`,`created_at` DESC),
  KEY `satisfaction_staff` (`staff_id`),
  CONSTRAINT `fk_satisfaction_customer_id` FOREIGN KEY (`customer_id`) REFERENCES `users` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_satisfaction_org_id` FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_satisfaction_staff_id` FOREIGN KEY (`staff_id`) REFERENCES `users` (`id`) ON DELETE SET NULL,
  CONSTRAINT `satisfaction_chk_1` CHECK ((`score` between 1 and 5))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `satisfaction`
--

LOCK TABLES `satisfaction` WRITE;
/*!40000 ALTER TABLE `satisfaction` DISABLE KEYS */;
/*!40000 ALTER TABLE `satisfaction` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `schema_migrations`
--

DROP TABLE IF EXISTS `schema_migrations`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `schema_migrations` (
  `name` varchar(255) NOT NULL,
  `applied_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `schema_migrations`
--

LOCK TABLES `schema_migrations` WRITE;
/*!40000 ALTER TABLE `schema_migrations` DISABLE KEYS */;
INSERT INTO `schema_migrations` VALUES ('001_init.sql','2026-12-11 13:16:03'),('002_platform.sql','2026-12-11 13:22:02'),('003_workspace_updates.sql','2026-12-11 13:22:02'),('004_task_rating_points.sql','2026-12-11 13:22:02'),('005_api_health.sql','2026-12-11 13:22:02'),('006_task_attachments.sql','2026-12-11 13:22:02');
/*!40000 ALTER TABLE `schema_migrations` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `staff_points`
--

DROP TABLE IF EXISTS `staff_points`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `staff_points` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `org_id` bigint NOT NULL,
  `user_id` bigint NOT NULL,
  `task_id` bigint DEFAULT NULL,
  `task_key` varchar(255) NOT NULL DEFAULT '',
  `points` int NOT NULL,
  `note` mediumtext NOT NULL DEFAULT (_utf8mb4''),
  `awarded_by` bigint DEFAULT NULL,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `fk_staff_points_awarded_by` (`awarded_by`),
  KEY `staff_points_user` (`user_id`,`created_at` DESC),
  KEY `staff_points_org` (`org_id`,`created_at` DESC),
  KEY `staff_points_task` (`task_id`),
  CONSTRAINT `fk_staff_points_awarded_by` FOREIGN KEY (`awarded_by`) REFERENCES `users` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_staff_points_org_id` FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_staff_points_task_id` FOREIGN KEY (`task_id`) REFERENCES `tasks` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_staff_points_user_id` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE,
  CONSTRAINT `staff_points_chk_1` CHECK ((`points` between 1 and 100))
) ENGINE=InnoDB AUTO_INCREMENT=3 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `staff_points`
--

LOCK TABLES `staff_points` WRITE;
/*!40000 ALTER TABLE `staff_points` DISABLE KEYS */;
INSERT INTO `staff_points` VALUES (1,2,8,1,'RAG-1',3,'امتیاز 3 ستاره تسک RAG-1 (تعیین‌شده توسط ایجادکننده)',1,'2026-12-14 08:59:30'),(2,2,8,7,'RAG-7',1,'امتیاز 1 ستاره تسک RAG-7 (تعیین‌شده توسط ایجادکننده)',1,'2026-12-14 10:45:13');
/*!40000 ALTER TABLE `staff_points` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `staff_rewards`
--

DROP TABLE IF EXISTS `staff_rewards`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `staff_rewards` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `org_id` bigint NOT NULL,
  `user_id` bigint NOT NULL,
  `title` varchar(255) NOT NULL,
  `amount` bigint NOT NULL DEFAULT '0',
  `note` mediumtext NOT NULL DEFAULT (_utf8mb4''),
  `status` varchar(255) NOT NULL DEFAULT 'granted',
  `created_by` bigint DEFAULT NULL,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `fk_staff_rewards_created_by` (`created_by`),
  KEY `staff_rewards_user` (`user_id`,`created_at` DESC),
  KEY `staff_rewards_org` (`org_id`,`created_at` DESC),
  CONSTRAINT `fk_staff_rewards_created_by` FOREIGN KEY (`created_by`) REFERENCES `users` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_staff_rewards_org_id` FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_staff_rewards_user_id` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `staff_rewards`
--

LOCK TABLES `staff_rewards` WRITE;
/*!40000 ALTER TABLE `staff_rewards` DISABLE KEYS */;
/*!40000 ALTER TABLE `staff_rewards` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `task_attachments`
--

DROP TABLE IF EXISTS `task_attachments`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `task_attachments` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `task_id` bigint NOT NULL,
  `uploader_id` bigint DEFAULT NULL,
  `filename` varchar(255) NOT NULL,
  `stored_name` varchar(255) NOT NULL,
  `content_type` varchar(255) NOT NULL DEFAULT '',
  `size_bytes` bigint NOT NULL DEFAULT '0',
  `kind` varchar(255) NOT NULL DEFAULT 'task',
  `note` mediumtext NOT NULL DEFAULT (_utf8mb4''),
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `fk_task_attachments_uploader_id` (`uploader_id`),
  KEY `idx_task_attachments_task` (`task_id`),
  CONSTRAINT `fk_task_attachments_task_id` FOREIGN KEY (`task_id`) REFERENCES `tasks` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_task_attachments_uploader_id` FOREIGN KEY (`uploader_id`) REFERENCES `users` (`id`) ON DELETE SET NULL
) ENGINE=InnoDB AUTO_INCREMENT=6 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `task_attachments`
--

LOCK TABLES `task_attachments` WRITE;
/*!40000 ALTER TABLE `task_attachments` DISABLE KEYS */;
INSERT INTO `task_attachments` VALUES (1,1,8,'4f6c0e6e393bf26299cc2f72f322fecc.png','1_1797237633986229495.png','image/png',1328791,'task','','2026-12-14 08:40:33'),(2,1,8,'3.png','1_1797237832627787466.png','image/png',219716,'task','','2026-12-14 08:43:52'),(3,1,8,'3.png','1_1797237849835729191.png','image/png',219716,'resolution','','2026-12-14 08:44:09'),(4,1,8,'4f6c0e6e393bf26299cc2f72f322fecc.png','1_1797237879623391820.png','image/png',1328791,'resolution','','2026-12-14 08:44:39'),(5,3,9,'12.png','3_1797238403051132178.png','image/png',141512,'resolution','','2026-12-14 08:53:23');
/*!40000 ALTER TABLE `task_attachments` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `task_comments`
--

DROP TABLE IF EXISTS `task_comments`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `task_comments` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `task_id` bigint NOT NULL,
  `author_id` bigint DEFAULT NULL,
  `body` mediumtext NOT NULL,
  `internal` tinyint(1) NOT NULL DEFAULT '0',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `fk_task_comments_author_id` (`author_id`),
  KEY `task_comments_task` (`task_id`,`created_at`),
  CONSTRAINT `fk_task_comments_author_id` FOREIGN KEY (`author_id`) REFERENCES `users` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_task_comments_task_id` FOREIGN KEY (`task_id`) REFERENCES `tasks` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB AUTO_INCREMENT=2 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `task_comments`
--

LOCK TABLES `task_comments` WRITE;
/*!40000 ALTER TABLE `task_comments` DISABLE KEYS */;
INSERT INTO `task_comments` VALUES (1,3,8,'@admin سلام',0,'2026-12-14 08:37:10');
/*!40000 ALTER TABLE `task_comments` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `task_history`
--

DROP TABLE IF EXISTS `task_history`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `task_history` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `task_id` bigint NOT NULL,
  `user_id` bigint DEFAULT NULL,
  `field` varchar(255) NOT NULL,
  `old_value` mediumtext NOT NULL DEFAULT (_utf8mb4''),
  `new_value` mediumtext NOT NULL DEFAULT (_utf8mb4''),
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `fk_task_history_user_id` (`user_id`),
  KEY `task_history_task` (`task_id`,`created_at` DESC),
  CONSTRAINT `fk_task_history_task_id` FOREIGN KEY (`task_id`) REFERENCES `tasks` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_task_history_user_id` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE SET NULL
) ENGINE=InnoDB AUTO_INCREMENT=26 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `task_history`
--

LOCK TABLES `task_history` WRITE;
/*!40000 ALTER TABLE `task_history` DISABLE KEYS */;
INSERT INTO `task_history` VALUES (1,1,1,'ایجاد','','جستجوی اسناد','2026-12-14 08:33:18'),(2,2,1,'ایجاد زیرتسک','','ساب 1 = سرچ','2026-12-14 08:33:18'),(3,3,1,'ایجاد زیرتسک','','ساب 2 اجرا','2026-12-14 08:33:18'),(4,1,8,'وضعیت','آماده انجام','در حال انجام','2026-12-14 08:35:18'),(5,1,8,'وضعیت','در حال انجام','آماده انجام','2026-12-14 08:37:35'),(6,1,8,'وضعیت','آماده انجام','در حال انجام','2026-12-14 08:37:39'),(7,1,8,'وضعیت','در حال انجام','بازبینی','2026-12-14 08:37:41'),(8,3,1,'وضعیت','آماده انجام','انجام‌شده','2026-12-14 08:38:57'),(9,2,1,'وضعیت','آماده انجام','انجام‌شده','2026-12-14 08:39:13'),(10,1,1,'وضعیت','بازبینی','رد شده','2026-12-14 08:39:24'),(11,1,1,'وضعیت','رد شده','انجام‌شده','2026-12-14 08:59:30'),(18,7,1,'ایجاد','','تستی','2026-12-14 10:43:29'),(19,8,1,'ایجاد زیرتسک','','انجام','2026-12-14 10:43:29'),(20,9,1,'ایجاد زیرتسک','','اجرا','2026-12-14 10:43:29'),(21,7,8,'وضعیت','آماده انجام','در حال انجام','2026-12-14 10:44:04'),(22,7,8,'وضعیت','در حال انجام','بازبینی','2026-12-14 10:44:38'),(23,9,1,'وضعیت','آماده انجام','انجام‌شده','2026-12-14 10:44:55'),(24,8,1,'وضعیت','آماده انجام','انجام‌شده','2026-12-14 10:45:05'),(25,7,1,'وضعیت','بازبینی','انجام‌شده','2026-12-14 10:45:13');
/*!40000 ALTER TABLE `task_history` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `task_referrals`
--

DROP TABLE IF EXISTS `task_referrals`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `task_referrals` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `task_id` bigint NOT NULL,
  `from_user` bigint DEFAULT NULL,
  `to_user` bigint DEFAULT NULL,
  `to_unit` bigint DEFAULT NULL,
  `note` mediumtext NOT NULL DEFAULT (_utf8mb4''),
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `fk_task_referrals_from_user` (`from_user`),
  KEY `fk_task_referrals_to_user` (`to_user`),
  KEY `fk_task_referrals_to_unit` (`to_unit`),
  KEY `task_referrals_task` (`task_id`,`created_at`),
  CONSTRAINT `fk_task_referrals_from_user` FOREIGN KEY (`from_user`) REFERENCES `users` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_task_referrals_task_id` FOREIGN KEY (`task_id`) REFERENCES `tasks` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_task_referrals_to_unit` FOREIGN KEY (`to_unit`) REFERENCES `units` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_task_referrals_to_user` FOREIGN KEY (`to_user`) REFERENCES `users` (`id`) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `task_referrals`
--

LOCK TABLES `task_referrals` WRITE;
/*!40000 ALTER TABLE `task_referrals` DISABLE KEYS */;
/*!40000 ALTER TABLE `task_referrals` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `tasks`
--

DROP TABLE IF EXISTS `tasks`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `tasks` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `org_id` bigint NOT NULL,
  `project_id` bigint DEFAULT NULL,
  `parent_id` bigint DEFAULT NULL,
  `key` varchar(255) NOT NULL,
  `title` varchar(255) NOT NULL,
  `description` mediumtext NOT NULL DEFAULT (_utf8mb4''),
  `type` varchar(255) NOT NULL DEFAULT 'task',
  `category` varchar(255) NOT NULL DEFAULT '',
  `status` varchar(255) NOT NULL DEFAULT 'new',
  `priority` varchar(255) NOT NULL DEFAULT 'medium',
  `source` varchar(255) NOT NULL DEFAULT 'internal',
  `ticket_id` bigint DEFAULT NULL,
  `creator_id` bigint DEFAULT NULL,
  `assignee_id` bigint DEFAULT NULL,
  `current_unit_id` bigint DEFAULT NULL,
  `current_holder_id` bigint DEFAULT NULL,
  `due_date` date DEFAULT NULL,
  `estimate_hours` decimal(7,1) DEFAULT NULL,
  `spent_hours` decimal(7,1) NOT NULL DEFAULT '0.0',
  `resolution` mediumtext NOT NULL DEFAULT (_utf8mb4''),
  `position` int NOT NULL DEFAULT '0',
  `completed_at` datetime DEFAULT NULL,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `search_text` mediumtext NOT NULL DEFAULT (_utf8mb4''),
  `rating` smallint NOT NULL DEFAULT '0',
  `rated_by` bigint DEFAULT NULL,
  `points_awarded` tinyint(1) NOT NULL DEFAULT '0',
  `sub_description` mediumtext NOT NULL DEFAULT (_utf8mb4''),
  PRIMARY KEY (`id`),
  UNIQUE KEY `key` (`key`),
  KEY `fk_tasks_current_unit_id` (`current_unit_id`),
  KEY `tasks_org_status` (`org_id`,`status`),
  KEY `tasks_assignee` (`assignee_id`,`status`),
  KEY `tasks_holder` (`current_holder_id`,`status`),
  KEY `tasks_creator` (`creator_id`),
  KEY `tasks_project` (`project_id`,`status`,`position`),
  KEY `tasks_parent` (`parent_id`),
  KEY `tasks_due` (`due_date`),
  KEY `tasks_created` (`created_at` DESC),
  KEY `fk_tasks_rated_by` (`rated_by`),
  KEY `tasks_rating_idx` (`rating`),
  KEY `tasks_points_awarded_idx` (`points_awarded`),
  CONSTRAINT `fk_tasks_assignee_id` FOREIGN KEY (`assignee_id`) REFERENCES `users` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_tasks_creator_id` FOREIGN KEY (`creator_id`) REFERENCES `users` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_tasks_current_holder_id` FOREIGN KEY (`current_holder_id`) REFERENCES `users` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_tasks_current_unit_id` FOREIGN KEY (`current_unit_id`) REFERENCES `units` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_tasks_org_id` FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_tasks_parent_id` FOREIGN KEY (`parent_id`) REFERENCES `tasks` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_tasks_project_id` FOREIGN KEY (`project_id`) REFERENCES `projects` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_tasks_rated_by` FOREIGN KEY (`rated_by`) REFERENCES `users` (`id`) ON DELETE SET NULL,
  CONSTRAINT `tasks_rating_check` CHECK ((`rating` between 0 and 5))
) ENGINE=InnoDB AUTO_INCREMENT=10 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `tasks`
--

LOCK TABLES `tasks` WRITE;
/*!40000 ALTER TABLE `tasks` DISABLE KEYS */;
INSERT INTO `tasks` VALUES (1,2,1,NULL,'RAG-1','جستجوی اسناد','توضیح تسک = توضیح \nمعیار پذیرش = عیار ','task','چت بات','done','medium','internal',NULL,1,8,NULL,8,'2026-12-16',NULL,0.0,'5',0,'2026-12-14 08:59:30','2026-12-14 08:33:18','2026-12-14 08:59:30','rag-1 جستجوی اسناد چت بات توضیح تسک = توضیح معیار پذیرش = عیار',3,1,1,''),(2,2,1,1,'RAG-2','ساب 1 = سرچ','','task','چت بات','done','medium','internal',NULL,1,NULL,NULL,1,NULL,NULL,0.0,'85',0,'2026-12-14 08:39:13','2026-12-14 08:33:18','2026-12-14 08:39:13','rag-2 ساب 1 = سرچ توضیح ساب 1 چت بات',0,NULL,0,'توضیح ساب 1'),(3,2,1,1,'RAG-3','ساب 2 اجرا','','task','چت بات','done','medium','internal',NULL,1,NULL,NULL,1,NULL,NULL,0.0,'خن',0,'2026-12-14 08:38:57','2026-12-14 08:33:18','2026-12-14 08:38:57','rag-3 ساب 2 اجرا توضیح ساب 2 چت بات',0,NULL,0,'توضیح ساب 2'),(7,2,1,NULL,'RAG-7','تستی','شرح','task','چت بات','done','medium','internal',NULL,1,8,NULL,8,NULL,NULL,0.0,'4',0,'2026-12-14 10:45:13','2026-12-14 10:43:29','2026-12-14 10:45:13','rag-7 تستی چت بات شرح',1,1,1,''),(8,2,1,7,'RAG-8','انجام','','task','چت بات','done','medium','internal',NULL,1,NULL,NULL,1,NULL,NULL,0.0,'4',0,'2026-12-14 10:45:05','2026-12-14 10:43:29','2026-12-14 10:45:05','rag-8 انجام چت بات',0,NULL,0,''),(9,2,1,7,'RAG-9','اجرا','','task','چت بات','done','medium','internal',NULL,1,NULL,NULL,1,NULL,NULL,0.0,'4',0,'2026-12-14 10:44:55','2026-12-14 10:43:29','2026-12-14 10:44:55','rag-9 اجرا چت بات',0,NULL,0,'');
/*!40000 ALTER TABLE `tasks` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `ticket_messages`
--

DROP TABLE IF EXISTS `ticket_messages`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `ticket_messages` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `ticket_id` bigint NOT NULL,
  `author_id` bigint DEFAULT NULL,
  `body` mediumtext NOT NULL,
  `internal` tinyint(1) NOT NULL DEFAULT '0',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `fk_ticket_messages_author_id` (`author_id`),
  KEY `ticket_messages_ticket` (`ticket_id`,`created_at`),
  CONSTRAINT `fk_ticket_messages_author_id` FOREIGN KEY (`author_id`) REFERENCES `users` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_ticket_messages_ticket_id` FOREIGN KEY (`ticket_id`) REFERENCES `tickets` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `ticket_messages`
--

LOCK TABLES `ticket_messages` WRITE;
/*!40000 ALTER TABLE `ticket_messages` DISABLE KEYS */;
/*!40000 ALTER TABLE `ticket_messages` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `tickets`
--

DROP TABLE IF EXISTS `tickets`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `tickets` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `org_id` bigint NOT NULL,
  `number` varchar(255) NOT NULL,
  `customer_id` bigint DEFAULT NULL,
  `project_id` bigint DEFAULT NULL,
  `subject` varchar(255) NOT NULL,
  `body` mediumtext NOT NULL DEFAULT (_utf8mb4''),
  `category` varchar(255) NOT NULL DEFAULT '',
  `priority` varchar(255) NOT NULL DEFAULT 'medium',
  `status` varchar(255) NOT NULL DEFAULT 'open',
  `assignee_id` bigint DEFAULT NULL,
  `task_id` bigint DEFAULT NULL,
  `resolution` mediumtext NOT NULL DEFAULT (_utf8mb4''),
  `first_response_at` datetime DEFAULT NULL,
  `closed_at` datetime DEFAULT NULL,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `search_text` mediumtext NOT NULL DEFAULT (_utf8mb4''),
  PRIMARY KEY (`id`),
  UNIQUE KEY `number` (`number`),
  KEY `fk_tickets_project_id` (`project_id`),
  KEY `fk_tickets_task_id` (`task_id`),
  KEY `tickets_org_status` (`org_id`,`status`,`created_at` DESC),
  KEY `tickets_customer` (`customer_id`,`created_at` DESC),
  KEY `tickets_assignee` (`assignee_id`,`status`),
  CONSTRAINT `fk_tickets_assignee_id` FOREIGN KEY (`assignee_id`) REFERENCES `users` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_tickets_customer_id` FOREIGN KEY (`customer_id`) REFERENCES `users` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_tickets_org_id` FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`) ON DELETE CASCADE,
  CONSTRAINT `fk_tickets_project_id` FOREIGN KEY (`project_id`) REFERENCES `projects` (`id`) ON DELETE SET NULL,
  CONSTRAINT `fk_tickets_task_id` FOREIGN KEY (`task_id`) REFERENCES `tasks` (`id`) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `tickets`
--

LOCK TABLES `tickets` WRITE;
/*!40000 ALTER TABLE `tickets` DISABLE KEYS */;
/*!40000 ALTER TABLE `tickets` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `units`
--

DROP TABLE IF EXISTS `units`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `units` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `org_id` bigint NOT NULL,
  `name` varchar(255) NOT NULL,
  `kind` varchar(255) NOT NULL DEFAULT 'dev',
  `seat_limit` int NOT NULL DEFAULT '20',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `org_id` (`org_id`,`name`),
  CONSTRAINT `fk_units_org_id` FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`) ON DELETE CASCADE,
  CONSTRAINT `units_chk_1` CHECK ((`seat_limit` > 0))
) ENGINE=InnoDB AUTO_INCREMENT=22 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `units`
--

LOCK TABLES `units` WRITE;
/*!40000 ALTER TABLE `units` DISABLE KEYS */;
INSERT INTO `units` VALUES (6,2,'برنامه نویسی','dev',20,'2026-12-13 17:38:19'),(7,2,'مدیریت','مدیریت',3,'2026-12-13 17:52:22');
/*!40000 ALTER TABLE `units` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Table structure for table `users`
--

DROP TABLE IF EXISTS `users`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `users` (
  `id` bigint NOT NULL AUTO_INCREMENT,
  `org_id` bigint DEFAULT NULL,
  `unit_id` bigint DEFAULT NULL,
  `username` varchar(255) NOT NULL,
  `password_hash` varchar(255) NOT NULL,
  `full_name` varchar(255) NOT NULL,
  `email` varchar(255) NOT NULL DEFAULT '',
  `phone` varchar(255) NOT NULL DEFAULT '',
  `role` varchar(255) NOT NULL,
  `job_title` varchar(255) NOT NULL DEFAULT '',
  `company` varchar(255) NOT NULL DEFAULT '',
  `active` tinyint(1) NOT NULL DEFAULT '1',
  `failed_logins` int NOT NULL DEFAULT '0',
  `locked_until` datetime DEFAULT NULL,
  `last_login` datetime DEFAULT NULL,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `username` (`username`),
  KEY `users_org_role` (`org_id`,`role`),
  KEY `users_unit` (`unit_id`),
  CONSTRAINT `fk_users_org_id` FOREIGN KEY (`org_id`) REFERENCES `organizations` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `fk_users_unit_id` FOREIGN KEY (`unit_id`) REFERENCES `units` (`id`) ON DELETE SET NULL,
  CONSTRAINT `users_chk_1` CHECK ((`role` in (_utf8mb4'super_admin',_utf8mb4'org_manager',_utf8mb4'project_manager',_utf8mb4'supervisor',_utf8mb4'developer',_utf8mb4'support',_utf8mb4'customer')))
) ENGINE=InnoDB AUTO_INCREMENT=10 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
/*!40101 SET character_set_client = @saved_cs_client */;

--
-- Dumping data for table `users`
--

LOCK TABLES `users` WRITE;
/*!40000 ALTER TABLE `users` DISABLE KEYS */;
INSERT INTO `users` VALUES (1,2,7,'admin','$2a$10$vgZ/KJVJ5t8CqO9OCuzcZOk1IIxIa2E4vvkhOEhi/O1P7JJKQ6us2','مدیر ارشد پلتفرم','nextron.team@gmail.com','09331516505','super_admin','ادمین','',1,0,NULL,'2026-12-14 12:52:42','2026-12-11 13:55:02'),(3,2,6,'shayan','$2a$10$VB.YI6pu7LLQlwBIcxAEyOU2V8XLJej5wcIKRGFoVTlPrLUbzF9La','سید شایان تقوی','shayan.taghavi1385@gmail.com','09929534190','developer','کارآموز','',1,0,NULL,'2026-12-14 10:57:09','2026-12-14 05:49:01'),(4,2,6,'sogand','$2a$10$z5T2RzcLT1PONDRPGQ5t.O2sc3cd3R0YnpI.jS/giwwWHwgecu2my','سوگند موسی پور','sogand07qp@gmail.com','09935748825','developer','کارآموز','',1,0,NULL,NULL,'2026-12-14 05:50:18'),(5,2,6,'taha','$2a$10$07I2L6LmMKJo/VyA9ksC0.1XCaXeC0g2dVghnwr5LP/2zxvqCJz6S','طاها پرنیان خوی','artanw.999@gmail.com','09102328168','developer','کارآموز','',1,0,NULL,NULL,'2026-12-14 05:51:28'),(6,2,6,'parsa','$2a$10$kCxPstgANDSgnNwDzDA67OZH7KONATDh.vGPp3zsimpiblwQOIPtC','پارسا سعیدی','psaeidik@gmail.com','09392355248','developer','کارآموز','',1,0,NULL,'2026-12-14 06:23:37','2026-12-14 05:52:45'),(7,2,6,'ariana','$2a$10$IAE7S/wFlF7CCgIwayjcS.M..f1HMQZPvm6JvbMdOXjjWPpZodxw.','آریانا عربلو','ariana.aravloo@gmail.com','09030549244','developer','کارآموز','',1,0,NULL,'2026-12-14 06:57:02','2026-12-14 05:54:23'),(8,2,6,'heliya','$2a$10$gd2IJc0LMcP5/tuIPmPmLOW/UQBh/ZnDJ1jy2e.3BX2GbsMUhKkta','هلیا غفوری','ghafoorheli@gmail.com','09102922003','developer','کارآموز','',1,0,NULL,'2026-12-14 10:57:39','2026-12-14 06:06:51'),(9,2,7,'amissenmo','$2a$10$5j9v8nL4H1Uj.TOdCJgn9uJwBFhNlr.gTo3IGhv.AB19DuJNEwTs.','امیر حسین مرادی','@','','project_manager','اسکرام مستر','',1,0,NULL,'2026-12-14 10:53:36','2026-12-14 06:18:42');
/*!40000 ALTER TABLE `users` ENABLE KEYS */;
UNLOCK TABLES;

--
-- Dumping events for database 'kronir_crm'
--

--
-- Dumping routines for database 'kronir_crm'
--
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

-- Dump completed on 2026-12-15  8:06:35

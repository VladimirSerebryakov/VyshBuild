\getenv store_password STORE_DB_PASSWORD
\getenv analyze_password ANALYZE_DB_PASSWORD

CREATE USER store_user PASSWORD :'store_password';
CREATE USER analyze_user PASSWORD :'analyze_password';

CREATE DATABASE store_db OWNER store_user;
CREATE DATABASE analyze_db OWNER analyze_user;

REVOKE ALL ON DATABASE store_db FROM PUBLIC;
REVOKE ALL ON DATABASE analyze_db FROM PUBLIC;

\connect store_db store_user
\include /migrations/store/001_create_artifacts.sql

\connect analyze_db analyze_user
\include /migrations/analyze/001_create_submissions_and_reports.sql

CREATE DATABASE application;
CREATE DATABASE leverage;
CREATE DATABASE macro;
CREATE DATABASE decision;

CREATE USER app WITH ENCRYPTED PASSWORD 'app';
GRANT ALL PRIVILEGES ON DATABASE application TO app;

CREATE USER leverage WITH ENCRYPTED PASSWORD 'leverage';
GRANT ALL PRIVILEGES ON DATABASE leverage TO leverage;

CREATE USER macro WITH ENCRYPTED PASSWORD 'm';
GRANT ALL PRIVILEGES ON DATABASE macro TO macro;

CREATE USER decision WITH ENCRYPTED PASSWORD 'd';
GRANT ALL PRIVILEGES ON DATABASE decision TO decision;

-- Выдать права на создание объектов в схеме public для каждого пользователя
\connect application
ALTER SCHEMA public OWNER TO app;
GRANT USAGE, CREATE ON SCHEMA public TO app;
\connect leverage
ALTER SCHEMA public OWNER TO leverage;
GRANT USAGE, CREATE ON SCHEMA public TO leverage;
\connect macro
ALTER SCHEMA public OWNER TO macro;
GRANT USAGE, CREATE ON SCHEMA public TO macro;
\connect decision
ALTER SCHEMA public OWNER TO decision;
GRANT USAGE, CREATE ON SCHEMA public TO decision;



CREATE TABLE ip_ban(
  id SERIAL PRIMARY KEY,
  ip TEXT NOT NULL,
  banned_until TIMESTAMP
);

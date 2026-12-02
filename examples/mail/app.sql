CREATE TABLE accounts (
  email   VARCHAR(255) NOT NULL,
  plan    VARCHAR(16)  NOT NULL,
  deleted TINYINT      NOT NULL DEFAULT 0
);
INSERT INTO accounts (email, plan, deleted) VALUES
  ('alice@example.com', 'pro',  0),
  ('bob@example.com',   'free', 0),
  ('carol@example.com', 'free', 0),
  ('Dave@Example.com',  'free', 0),
  ('erin@example.com',  'free', 1);

CREATE TABLE mailboxes (
  address    TEXT NOT NULL,
  quota_plan TEXT NOT NULL
);
INSERT INTO mailboxes (address, quota_plan) VALUES
  ('alice@example.com', 'pro'),
  ('bob@example.com',   'pro'),
  ('dave@example.com',  'free'),
  ('erin@example.com',  'free');

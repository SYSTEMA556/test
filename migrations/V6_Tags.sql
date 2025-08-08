CREATE INDEX idx_tags_name ON tags USING GIN(to_tsvector('english', name));

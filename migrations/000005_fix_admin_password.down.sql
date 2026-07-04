UPDATE users
SET password_hash = '$2a$10$foaVYg3HruCjTv8xkLU8bOlTtcb7vp57fW3o9W8je3q3X36uLGUnW',
    updated_at = NOW()
WHERE username = 'admin'
  AND tenant_id = 'default';

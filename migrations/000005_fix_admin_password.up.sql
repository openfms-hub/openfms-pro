UPDATE users
SET password_hash = '$2a$10$R2yWYk2lc9nI1Pl931qKTe0IR3nClLdF66x7Z6c9Ng/LTzJpmhfyG',
    updated_at = NOW()
WHERE username = 'admin'
  AND tenant_id = 'default';

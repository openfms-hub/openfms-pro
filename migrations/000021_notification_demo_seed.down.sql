DELETE FROM notification_records
WHERE payload->>'source' = 'demo_seed_v2';

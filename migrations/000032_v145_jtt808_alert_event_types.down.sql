DELETE FROM event_types
WHERE code IN ('sos', 'power_off', 'vibration')
  AND metadata ->> 'source' = 'v1_45_jtt808_alarm';

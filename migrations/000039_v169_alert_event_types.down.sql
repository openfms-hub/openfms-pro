DELETE FROM event_types
WHERE code IN ('positioning_fault')
  AND metadata ->> 'source' = 'v1_69_jtt808_alarm';

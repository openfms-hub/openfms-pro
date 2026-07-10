DELETE FROM telemetry_observations
WHERE quality->>'source' = 'demo_playback_track_v1_3';

INSERT INTO telemetry_observations (
    tenant_id,
    org_id,
    asset_id,
    device_id,
    identity_id,
    asset_type,
    device_type,
    protocol,
    observed_device_id,
    ts,
    received_at,
    ingest_seq,
    observation_id,
    position,
    coord_system,
    display_position,
    display_coord_system,
    lat,
    lng,
    altitude,
    speed,
    heading,
    satellites,
    ignition,
    odometer,
    fuel_level,
    sensor_payload,
    quality
)
SELECT
    device.tenant_id,
    asset.org_id,
    asset.id,
    device.id,
    identity.id,
    'vehicle',
    'mdvr',
    'jtt808',
    'MDVR-SH-002',
    point.ts,
    point.ts + INTERVAL '3 seconds',
    0,
    point.observation_id,
    ST_SetSRID(ST_MakePoint(point.lng, point.lat), 4326),
    'wgs84',
    ST_SetSRID(ST_MakePoint(point.display_lng, point.display_lat), 4326),
    'gcj02',
    point.lat,
    point.lng,
    point.altitude,
    point.speed,
    point.heading,
    point.satellites,
    point.ignition,
    point.odometer,
    point.fuel_level,
    jsonb_build_object(
        'door_open', point.door_open,
        'fuel_level', point.fuel_level,
        'media', jsonb_build_object(
            'channels', jsonb_build_array(
                jsonb_build_object('channel_no', 'CH1', 'status', 'active'),
                jsonb_build_object('channel_no', 'CH2', 'status', 'active')
            )
        )
    ),
    jsonb_build_object('source', 'demo_playback_track_v1_3', 'valid', true, 'positioning', jsonb_build_array('gps', 'beidou'))
FROM devices device
JOIN assets asset
  ON asset.id = '30000000-0000-0000-0000-000000000002'::uuid
 AND asset.tenant_id = device.tenant_id
LEFT JOIN device_identities identity
  ON identity.device_id = device.id
 AND identity.identity_type = 'terminal_id'
 AND identity.normalized_value = 'MDVR-SH-002'
JOIN (
    VALUES
        ('65000000-0000-0000-0000-000000000101'::uuid, '2026-07-05 10:00:00+08'::timestamptz, 31.2085, 121.4262, 31.2063, 121.4306, 7.8, 18.0, 72.0, 10, TRUE, 8466.1, 55.0, FALSE),
        ('65000000-0000-0000-0000-000000000102'::uuid, '2026-07-05 10:04:00+08'::timestamptz, 31.2098, 121.4304, 31.2076, 121.4348, 8.1, 32.0, 78.0, 10, TRUE, 8468.2, 54.5, FALSE),
        ('65000000-0000-0000-0000-000000000103'::uuid, '2026-07-05 10:08:00+08'::timestamptz, 31.2112, 121.4348, 31.2090, 121.4392, 8.4, 45.0, 83.0, 11, TRUE, 8470.6, 54.0, FALSE),
        ('65000000-0000-0000-0000-000000000104'::uuid, '2026-07-05 10:12:00+08'::timestamptz, 31.2126, 121.4391, 31.2104, 121.4435, 8.9, 58.0, 96.0, 11, TRUE, 8473.1, 53.2, FALSE),
        ('65000000-0000-0000-0000-000000000105'::uuid, '2026-07-05 10:16:00+08'::timestamptz, 31.2138, 121.4430, 31.2116, 121.4474, 9.0, 62.0, 108.0, 12, TRUE, 8475.4, 52.4, FALSE),
        ('65000000-0000-0000-0000-000000000106'::uuid, '2026-07-05 10:20:00+08'::timestamptz, 31.2149, 121.4488, 31.2127, 121.4532, 9.0, 64.5, 118.0, 12, TRUE, 8476.8, 51.2, TRUE),
        ('65000000-0000-0000-0000-000000000107'::uuid, '2026-07-05 10:24:00+08'::timestamptz, 31.2164, 121.4521, 31.2142, 121.4565, 9.2, 48.0, 126.0, 11, TRUE, 8478.7, 50.8, FALSE),
        ('65000000-0000-0000-0000-000000000108'::uuid, '2026-07-05 10:28:00+08'::timestamptz, 31.2182, 121.4550, 31.2160, 121.4594, 9.5, 35.0, 142.0, 10, TRUE, 8480.3, 50.1, FALSE),
        ('65000000-0000-0000-0000-000000000109'::uuid, '2026-07-05 10:32:00+08'::timestamptz, 31.2201, 121.4574, 31.2179, 121.4618, 9.8, 24.0, 155.0, 10, TRUE, 8481.5, 49.7, FALSE),
        ('65000000-0000-0000-0000-000000000110'::uuid, '2026-07-05 10:36:00+08'::timestamptz, 31.2220, 121.4593, 31.2198, 121.4637, 10.0, 0.0, 160.0, 9, FALSE, 8482.0, 49.5, FALSE)
) AS point(observation_id, ts, lat, lng, display_lat, display_lng, altitude, speed, heading, satellites, ignition, odometer, fuel_level, door_open)
  ON TRUE
WHERE device.id = '20000000-0000-0000-0000-000000000004'
ON CONFLICT (tenant_id, device_id, ts, ingest_seq) DO UPDATE
SET
    identity_id = EXCLUDED.identity_id,
    org_id = EXCLUDED.org_id,
    asset_id = EXCLUDED.asset_id,
    position = EXCLUDED.position,
    display_position = EXCLUDED.display_position,
    lat = EXCLUDED.lat,
    lng = EXCLUDED.lng,
    altitude = EXCLUDED.altitude,
    speed = EXCLUDED.speed,
    heading = EXCLUDED.heading,
    satellites = EXCLUDED.satellites,
    ignition = EXCLUDED.ignition,
    odometer = EXCLUDED.odometer,
    fuel_level = EXCLUDED.fuel_level,
    sensor_payload = EXCLUDED.sensor_payload,
    quality = EXCLUDED.quality;

INSERT INTO asset_state_snapshots (
    asset_id,
    tenant_id,
    last_telemetry_at,
    last_position,
    coord_system,
    display_position,
    display_coord_system,
    speed,
    heading,
    altitude,
    online_status,
    motion_status,
    ignition,
    fuel_level,
    odometer,
    current_device_id,
    sensor_state,
    updated_at
)
SELECT
    observation.asset_id,
    observation.tenant_id,
    observation.ts,
    observation.position,
    observation.coord_system,
    observation.display_position,
    observation.display_coord_system,
    observation.speed,
    observation.heading,
    observation.altitude,
    'online',
    CASE
        WHEN COALESCE(observation.speed, 0) > 5 THEN 'moving'
        WHEN COALESCE(observation.ignition, FALSE) THEN 'idle'
        ELSE 'stopped'
    END,
    observation.ignition,
    observation.fuel_level,
    observation.odometer,
    observation.device_id,
    observation.sensor_payload,
    NOW()
FROM telemetry_observations observation
WHERE observation.asset_id = '30000000-0000-0000-0000-000000000002'::uuid
  AND observation.device_id = '20000000-0000-0000-0000-000000000004'::uuid
  AND observation.ts = '2026-07-05 10:36:00+08'::timestamptz
ON CONFLICT (asset_id) DO UPDATE
SET
    last_telemetry_at = EXCLUDED.last_telemetry_at,
    last_position = EXCLUDED.last_position,
    coord_system = EXCLUDED.coord_system,
    display_position = EXCLUDED.display_position,
    display_coord_system = EXCLUDED.display_coord_system,
    speed = EXCLUDED.speed,
    heading = EXCLUDED.heading,
    altitude = EXCLUDED.altitude,
    online_status = EXCLUDED.online_status,
    motion_status = EXCLUDED.motion_status,
    ignition = EXCLUDED.ignition,
    fuel_level = EXCLUDED.fuel_level,
    odometer = EXCLUDED.odometer,
    current_device_id = EXCLUDED.current_device_id,
    sensor_state = EXCLUDED.sensor_state,
    updated_at = NOW();

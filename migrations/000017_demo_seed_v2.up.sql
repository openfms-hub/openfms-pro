INSERT INTO persons (
    id,
    tenant_id,
    org_id,
    name,
    phone,
    employee_no,
    status,
    metadata,
    created_at,
    updated_at
)
SELECT
    seed.id,
    tenant.id,
    seed.org_id,
    seed.name,
    seed.phone,
    seed.employee_no,
    'active',
    jsonb_build_object('source', 'demo_seed_v2'),
    NOW(),
    NOW()
FROM tenants tenant
JOIN (
    VALUES
        ('60000000-0000-0000-0000-000000000001'::uuid, '10000000-0000-0000-0000-000000000001'::uuid, '张明', '13900001001', 'DRV-SH-001'),
        ('60000000-0000-0000-0000-000000000002'::uuid, '10000000-0000-0000-0000-000000000001'::uuid, '李娜', '13900001002', 'DRV-SH-002'),
        ('60000000-0000-0000-0000-000000000003'::uuid, '10000000-0000-0000-0000-000000000002'::uuid, '王强', '13900002001', 'DRV-BJ-001')
) AS seed(id, org_id, name, phone, employee_no)
  ON tenant.slug = 'default'
ON CONFLICT (id) DO UPDATE
SET
    org_id = EXCLUDED.org_id,
    name = EXCLUDED.name,
    phone = EXCLUDED.phone,
    employee_no = EXCLUDED.employee_no,
    metadata = EXCLUDED.metadata,
    updated_at = NOW();

INSERT INTO drivers (
    id,
    tenant_id,
    person_id,
    license_no,
    license_class,
    license_expiry,
    status,
    metadata,
    created_at,
    updated_at
)
SELECT
    seed.id,
    person.tenant_id,
    seed.person_id,
    seed.license_no,
    seed.license_class,
    seed.license_expiry,
    'active',
    jsonb_build_object('source', 'demo_seed_v2'),
    NOW(),
    NOW()
FROM (
    VALUES
        ('61000000-0000-0000-0000-000000000001'::uuid, '60000000-0000-0000-0000-000000000001'::uuid, 'SH-A1-2026-001', 'b2', '2029-12-31'::date),
        ('61000000-0000-0000-0000-000000000002'::uuid, '60000000-0000-0000-0000-000000000002'::uuid, 'SH-C1-2026-002', 'c1', '2030-06-30'::date),
        ('61000000-0000-0000-0000-000000000003'::uuid, '60000000-0000-0000-0000-000000000003'::uuid, 'BJ-A2-2026-001', 'a2', '2028-09-30'::date)
) AS seed(id, person_id, license_no, license_class, license_expiry)
JOIN persons person ON person.id = seed.person_id
ON CONFLICT (id) DO UPDATE
SET
    license_no = EXCLUDED.license_no,
    license_class = EXCLUDED.license_class,
    license_expiry = EXCLUDED.license_expiry,
    status = EXCLUDED.status,
    metadata = EXCLUDED.metadata,
    updated_at = NOW();

INSERT INTO driver_asset_assignments (
    id,
    tenant_id,
    driver_id,
    asset_id,
    assignment_type,
    effective_from,
    metadata,
    created_at,
    updated_at
)
SELECT
    seed.id,
    driver.tenant_id,
    seed.driver_id,
    seed.asset_id,
    'primary',
    '2026-07-05 08:00:00+08'::timestamptz,
    jsonb_build_object('source', 'demo_seed_v2'),
    NOW(),
    NOW()
FROM (
    VALUES
        ('62000000-0000-0000-0000-000000000001'::uuid, '61000000-0000-0000-0000-000000000001'::uuid, '30000000-0000-0000-0000-000000000001'::uuid),
        ('62000000-0000-0000-0000-000000000002'::uuid, '61000000-0000-0000-0000-000000000002'::uuid, '30000000-0000-0000-0000-000000000002'::uuid),
        ('62000000-0000-0000-0000-000000000003'::uuid, '61000000-0000-0000-0000-000000000003'::uuid, '30000000-0000-0000-0000-000000000003'::uuid)
) AS seed(id, driver_id, asset_id)
JOIN drivers driver ON driver.id = seed.driver_id
ON CONFLICT (id) DO UPDATE
SET
    asset_id = EXCLUDED.asset_id,
    assignment_type = EXCLUDED.assignment_type,
    effective_from = EXCLUDED.effective_from,
    metadata = EXCLUDED.metadata,
    updated_at = NOW();

INSERT INTO devices (
    id,
    tenant_id,
    org_id,
    vendor_id,
    model_id,
    name,
    serial_no,
    protocol_hint,
    status,
    lifecycle_status,
    metadata,
    created_at,
    updated_at
)
SELECT
    '20000000-0000-0000-0000-000000000004'::uuid,
    tenant.id,
    '10000000-0000-0000-0000-000000000001'::uuid,
    vendor.id,
    model.id,
    '沪A1002 MDVR 主机',
    'MDVR-SH-002',
    'jtt808',
    'active',
    'installed',
    jsonb_build_object('source', 'demo_seed_v2', 'scenario', 'mdvr_with_cameras_io_rs232_adas_dms'),
    NOW(),
    NOW()
FROM tenants tenant
JOIN device_models model ON model.model_code = 'demo-mdvr'
JOIN device_vendors vendor ON vendor.id = model.vendor_id
WHERE tenant.slug = 'default'
ON CONFLICT (id) DO UPDATE
SET
    org_id = EXCLUDED.org_id,
    vendor_id = EXCLUDED.vendor_id,
    model_id = EXCLUDED.model_id,
    name = EXCLUDED.name,
    serial_no = EXCLUDED.serial_no,
    protocol_hint = EXCLUDED.protocol_hint,
    status = EXCLUDED.status,
    lifecycle_status = EXCLUDED.lifecycle_status,
    metadata = EXCLUDED.metadata,
    updated_at = NOW();

INSERT INTO device_identities (
    tenant_id,
    device_id,
    protocol,
    identity_type,
    raw_value,
    normalized_value,
    status,
    first_seen_at,
    last_seen_at,
    verified_at,
    metadata,
    created_at,
    updated_at
)
SELECT
    device.tenant_id,
    device.id,
    identity.protocol,
    identity.identity_type,
    identity.raw_value,
    identity.normalized_value,
    'verified',
    '2026-07-05 09:00:00+08'::timestamptz,
    '2026-07-05 10:20:00+08'::timestamptz,
    NOW(),
    jsonb_build_object('source', 'demo_seed_v2'),
    NOW(),
    NOW()
FROM devices device
CROSS JOIN (
    VALUES
        ('jtt808', 'terminal_id', 'MDVR-SH-002', 'MDVR-SH-002'),
        ('jtt808', 'imei', '860000000000002', '860000000000002')
) AS identity(protocol, identity_type, raw_value, normalized_value)
WHERE device.id = '20000000-0000-0000-0000-000000000004'
ON CONFLICT (tenant_id, protocol, identity_type, normalized_value)
WHERE tenant_id IS NOT NULL
DO UPDATE
SET
    device_id = EXCLUDED.device_id,
    status = EXCLUDED.status,
    last_seen_at = EXCLUDED.last_seen_at,
    verified_at = COALESCE(device_identities.verified_at, EXCLUDED.verified_at),
    metadata = EXCLUDED.metadata,
    updated_at = NOW();

INSERT INTO device_capabilities (tenant_id, device_id, capability_code, enabled, source, config)
SELECT
    device.tenant_id,
    device.id,
    capability.code,
    TRUE,
    'model',
    capability.config
FROM devices device
CROSS JOIN (
    VALUES
        ('gps', '{}'::jsonb),
        ('beidou', '{}'::jsonb),
        ('video_live', '{"channels":4}'::jsonb),
        ('event_clip', '{}'::jsonb),
        ('adas', '{}'::jsonb),
        ('dms', '{}'::jsonb),
        ('fuel_sensor', '{"source":"rs232"}'::jsonb),
        ('door_sensor', '{"source":"io"}'::jsonb)
) AS capability(code, config)
WHERE device.id = '20000000-0000-0000-0000-000000000004'
ON CONFLICT (tenant_id, device_id, capability_code) DO UPDATE
SET
    enabled = EXCLUDED.enabled,
    source = EXCLUDED.source,
    config = EXCLUDED.config,
    updated_at = NOW();

INSERT INTO asset_device_bindings (
    id,
    tenant_id,
    asset_id,
    device_id,
    binding_role,
    status,
    effective_from,
    installed_at,
    notes,
    metadata,
    created_at,
    updated_at
)
SELECT
    '63000000-0000-0000-0000-000000000001'::uuid,
    device.tenant_id,
    '30000000-0000-0000-0000-000000000002'::uuid,
    device.id,
    'video_device',
    'active',
    '2026-07-05 09:00:00+08'::timestamptz,
    '2026-07-05 09:00:00+08'::timestamptz,
    'Demo MDVR installed on 沪A1002 with cameras, IO door sensor, fuel sensor, ADAS and DMS.',
    jsonb_build_object('source', 'demo_seed_v2'),
    NOW(),
    NOW()
FROM devices device
WHERE device.id = '20000000-0000-0000-0000-000000000004'
ON CONFLICT (id) DO UPDATE
SET
    asset_id = EXCLUDED.asset_id,
    device_id = EXCLUDED.device_id,
    binding_role = EXCLUDED.binding_role,
    status = EXCLUDED.status,
    effective_from = EXCLUDED.effective_from,
    installed_at = EXCLUDED.installed_at,
    notes = EXCLUDED.notes,
    metadata = EXCLUDED.metadata,
    updated_at = NOW();

INSERT INTO device_components (
    id,
    tenant_id,
    device_id,
    component_type,
    channel_no,
    name,
    semantic_type,
    bus_type,
    direction,
    unit,
    calibration,
    status,
    metadata,
    created_at,
    updated_at
)
SELECT
    component.id,
    device.tenant_id,
    device.id,
    component.component_type,
    component.channel_no,
    component.name,
    component.semantic_type,
    component.bus_type,
    component.direction,
    component.unit,
    '{}'::jsonb,
    'active',
    jsonb_build_object('source', 'demo_seed_v2'),
    NOW(),
    NOW()
FROM devices device
CROSS JOIN (
    VALUES
        ('64000000-0000-0000-0000-000000000001'::uuid, 'media_channel', 'CH1', '前向摄像头', 'front_camera', 'internal', 'input', NULL),
        ('64000000-0000-0000-0000-000000000002'::uuid, 'media_channel', 'CH2', '驾驶室摄像头', 'cabin_camera', 'internal', 'input', NULL),
        ('64000000-0000-0000-0000-000000000003'::uuid, 'io_channel', 'DI1', '右侧门磁', 'door_open', 'io', 'input', NULL),
        ('64000000-0000-0000-0000-000000000004'::uuid, 'sensor_channel', 'RS232-1', '油位传感器', 'fuel_level', 'rs232', 'input', 'percent'),
        ('64000000-0000-0000-0000-000000000005'::uuid, 'algorithm', 'ADAS', 'ADAS 算法', 'adas', 'internal', NULL, NULL),
        ('64000000-0000-0000-0000-000000000006'::uuid, 'algorithm', 'DMS', 'DMS 算法', 'dms', 'internal', NULL, NULL)
) AS component(id, component_type, channel_no, name, semantic_type, bus_type, direction, unit)
WHERE device.id = '20000000-0000-0000-0000-000000000004'
ON CONFLICT ON CONSTRAINT uq_device_components_channel DO UPDATE
SET
    id = EXCLUDED.id,
    name = EXCLUDED.name,
    semantic_type = EXCLUDED.semantic_type,
    bus_type = EXCLUDED.bus_type,
    direction = EXCLUDED.direction,
    unit = EXCLUDED.unit,
    status = EXCLUDED.status,
    metadata = EXCLUDED.metadata,
    updated_at = NOW();

INSERT INTO media_channels (
    id,
    tenant_id,
    device_id,
    component_id,
    channel_no,
    name,
    channel_type,
    status,
    metadata,
    created_at,
    updated_at
)
SELECT
    media.id,
    component.tenant_id,
    component.device_id,
    component.id,
    media.channel_no,
    media.name,
    media.channel_type,
    'active',
    jsonb_build_object('source', 'demo_seed_v2', 'resolution', '1080p', 'codec', 'h264'),
    NOW(),
    NOW()
FROM (
    VALUES
        ('64500000-0000-0000-0000-000000000001'::uuid, 'CH1', '前向视频通道', 'front_camera'),
        ('64500000-0000-0000-0000-000000000002'::uuid, 'CH2', '驾驶室视频通道', 'cabin_camera')
) AS media(id, channel_no, name, channel_type)
JOIN device_components component
  ON component.device_id = '20000000-0000-0000-0000-000000000004'
 AND component.component_type = 'media_channel'
 AND component.channel_no = media.channel_no
ON CONFLICT ON CONSTRAINT uq_media_channels_device_channel DO UPDATE
SET
    id = EXCLUDED.id,
    component_id = EXCLUDED.component_id,
    name = EXCLUDED.name,
    channel_type = EXCLUDED.channel_type,
    status = EXCLUDED.status,
    metadata = EXCLUDED.metadata,
    updated_at = NOW();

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
    '10000000-0000-0000-0000-000000000001'::uuid,
    '30000000-0000-0000-0000-000000000002'::uuid,
    device.id,
    identity.id,
    'vehicle',
    'mdvr',
    'jtt808',
    'MDVR-SH-002',
    '2026-07-05 10:20:00+08'::timestamptz,
    '2026-07-05 10:20:03+08'::timestamptz,
    0,
    '65000000-0000-0000-0000-000000000001'::uuid,
    ST_SetSRID(ST_MakePoint(121.4488, 31.2149), 4326),
    'wgs84',
    ST_SetSRID(ST_MakePoint(121.4532, 31.2127), 4326),
    'gcj02',
    31.2149,
    121.4488,
    9,
    64.5,
    118,
    12,
    TRUE,
    8476.8,
    51.2,
    '{"door_open":true,"fuel_level":51.2,"adas":{"forward_collision":true,"severity":"warning"},"dms":{"driver_fatigue":false},"media":{"channels":[{"channel_no":"CH1","status":"active"},{"channel_no":"CH2","status":"active"}]}}'::jsonb,
    '{"source":"demo_seed_v2","valid":true,"positioning":["gps","beidou"]}'::jsonb
FROM devices device
LEFT JOIN device_identities identity
  ON identity.device_id = device.id
 AND identity.identity_type = 'terminal_id'
 AND identity.normalized_value = 'MDVR-SH-002'
WHERE device.id = '20000000-0000-0000-0000-000000000004'
ON CONFLICT (tenant_id, device_id, ts, ingest_seq) DO UPDATE
SET
    identity_id = EXCLUDED.identity_id,
    position = EXCLUDED.position,
    display_position = EXCLUDED.display_position,
    speed = EXCLUDED.speed,
    heading = EXCLUDED.heading,
    fuel_level = EXCLUDED.fuel_level,
    sensor_payload = EXCLUDED.sensor_payload,
    quality = EXCLUDED.quality;

INSERT INTO event_types (code, name, category, default_severity, is_system, metadata)
VALUES ('door_open', 'Door Open', 'device', 'warning', TRUE, '{}'::jsonb)
ON CONFLICT (code) DO NOTHING;

INSERT INTO alert_rules (
    id,
    tenant_id,
    code,
    name,
    type,
    severity,
    enabled,
    condition,
    metadata,
    created_at,
    updated_at
)
SELECT
    '66000000-0000-0000-0000-000000000001'::uuid,
    tenant.id,
    'adas_forward_collision_demo',
    'Demo ADAS Forward Collision Rule',
    'adas_warning',
    'warning',
    TRUE,
    '{"algorithm":"adas","event":"forward_collision"}'::jsonb,
    jsonb_build_object('source', 'demo_seed_v2'),
    NOW(),
    NOW()
FROM tenants tenant
WHERE tenant.slug = 'default'
ON CONFLICT (tenant_id, code)
WHERE code IS NOT NULL
DO UPDATE
SET
    name = EXCLUDED.name,
    type = EXCLUDED.type,
    severity = EXCLUDED.severity,
    condition = EXCLUDED.condition,
    metadata = EXCLUDED.metadata,
    updated_at = NOW();

INSERT INTO alert_rule_scopes (id, tenant_id, rule_id, scope_type, scope_id, include_descendants, created_at)
SELECT
    '66000000-0000-0000-0000-000000000002'::uuid,
    rule.tenant_id,
    rule.id,
    'asset',
    '30000000-0000-0000-0000-000000000002'::uuid,
    FALSE,
    NOW()
FROM alert_rules rule
WHERE rule.code = 'adas_forward_collision_demo'
ON CONFLICT (id) DO NOTHING;

INSERT INTO events (
    id,
    tenant_id,
    asset_id,
    device_id,
    driver_id,
    event_type,
    severity,
    ts,
    source,
    position,
    coord_system,
    payload,
    correlation_id,
    created_at
)
SELECT
    '67000000-0000-0000-0000-000000000001'::uuid,
    device.tenant_id,
    '30000000-0000-0000-0000-000000000002'::uuid,
    device.id,
    '61000000-0000-0000-0000-000000000002'::uuid,
    'adas_warning',
    'warning',
    '2026-07-05 10:20:00+08'::timestamptz,
    'device',
    ST_SetSRID(ST_MakePoint(121.4488, 31.2149), 4326),
    'wgs84',
    '{"algorithm":"adas","event":"forward_collision","channel_no":"CH1","speed":64.5}'::jsonb,
    '67000000-0000-0000-0000-000000000001'::uuid,
    NOW()
FROM devices device
WHERE device.id = '20000000-0000-0000-0000-000000000004'
ON CONFLICT (id) DO UPDATE
SET
    driver_id = EXCLUDED.driver_id,
    payload = EXCLUDED.payload,
    position = EXCLUDED.position,
    coord_system = EXCLUDED.coord_system;

INSERT INTO alerts (
    id,
    tenant_id,
    asset_id,
    device_id,
    driver_id,
    rule_id,
    event_id,
    type,
    severity,
    status,
    fingerprint,
    title,
    description,
    triggered_at,
    last_seen_at,
    metadata,
    created_at,
    updated_at
)
SELECT
    '67000000-0000-0000-0000-000000000002'::uuid,
    rule.tenant_id,
    '30000000-0000-0000-0000-000000000002'::uuid,
    '20000000-0000-0000-0000-000000000004'::uuid,
    '61000000-0000-0000-0000-000000000002'::uuid,
    rule.id,
    '67000000-0000-0000-0000-000000000001'::uuid,
    'adas_warning',
    'warning',
    'active',
    rule.tenant_id::text || ':30000000-0000-0000-0000-000000000002:adas_forward_collision',
    'ADAS forward collision warning',
    'MDVR reported an ADAS forward collision warning with event clip evidence.',
    '2026-07-05 10:20:00+08'::timestamptz,
    '2026-07-05 10:20:00+08'::timestamptz,
    jsonb_build_object('source', 'demo_seed_v2'),
    NOW(),
    NOW()
FROM alert_rules rule
WHERE rule.code = 'adas_forward_collision_demo'
ON CONFLICT (id) DO UPDATE
SET
    rule_id = EXCLUDED.rule_id,
    event_id = EXCLUDED.event_id,
    status = EXCLUDED.status,
    last_seen_at = EXCLUDED.last_seen_at,
    metadata = EXCLUDED.metadata,
    updated_at = NOW();

INSERT INTO alert_events (id, tenant_id, alert_id, event_type, occurred_at, payload)
SELECT
    '67000000-0000-0000-0000-000000000003'::uuid,
    alert.tenant_id,
    alert.id,
    'triggered',
    alert.triggered_at,
    jsonb_build_object('source', 'demo_seed_v2')
FROM alerts alert
WHERE alert.id = '67000000-0000-0000-0000-000000000002'
ON CONFLICT (id) DO NOTHING;

INSERT INTO media_objects (
    id,
    tenant_id,
    asset_id,
    device_id,
    driver_id,
    event_id,
    alert_id,
    channel_id,
    media_type,
    storage_uri,
    started_at,
    ended_at,
    duration_seconds,
    metadata,
    created_at
)
SELECT
    '68000000-0000-0000-0000-000000000001'::uuid,
    channel.tenant_id,
    '30000000-0000-0000-0000-000000000002'::uuid,
    channel.device_id,
    '61000000-0000-0000-0000-000000000002'::uuid,
    '67000000-0000-0000-0000-000000000001'::uuid,
    '67000000-0000-0000-0000-000000000002'::uuid,
    channel.id,
    'clip',
    's3://openfms-demo/events/adas-forward-collision-20260705T102000Z.mp4',
    '2026-07-05 10:19:50+08'::timestamptz,
    '2026-07-05 10:20:20+08'::timestamptz,
    30,
    '{"source":"demo_seed_v2","thumbnail_uri":"s3://openfms-demo/events/adas-forward-collision-thumb.jpg","codec":"h264","resolution":"1080p"}'::jsonb,
    NOW()
FROM media_channels channel
WHERE channel.id = '64500000-0000-0000-0000-000000000001'
ON CONFLICT (id) DO UPDATE
SET
    event_id = EXCLUDED.event_id,
    alert_id = EXCLUDED.alert_id,
    channel_id = EXCLUDED.channel_id,
    storage_uri = EXCLUDED.storage_uri,
    metadata = EXCLUDED.metadata;

INSERT INTO commands (
    id,
    tenant_id,
    device_id,
    asset_id,
    command_type,
    payload,
    status,
    requested_by,
    requested_at,
    expires_at,
    metadata,
    created_at,
    updated_at
)
SELECT
    '69000000-0000-0000-0000-000000000001'::uuid,
    device.tenant_id,
    device.id,
    '30000000-0000-0000-0000-000000000002'::uuid,
    'take_photo',
    '{"channel_no":"CH1","quality":"high"}'::jsonb,
    'acknowledged',
    account.id,
    '2026-07-05 10:22:00+08'::timestamptz,
    '2026-07-05 10:27:00+08'::timestamptz,
    jsonb_build_object('source', 'demo_seed_v2'),
    NOW(),
    NOW()
FROM devices device
LEFT JOIN accounts account ON account.tenant_id = device.tenant_id AND account.username = 'admin'
WHERE device.id = '20000000-0000-0000-0000-000000000004'
ON CONFLICT (id) DO UPDATE
SET
    status = EXCLUDED.status,
    payload = EXCLUDED.payload,
    requested_by = EXCLUDED.requested_by,
    metadata = EXCLUDED.metadata,
    updated_at = NOW();

INSERT INTO command_attempts (
    id,
    tenant_id,
    command_id,
    attempt_no,
    protocol,
    payload,
    status,
    sent_at,
    created_at
)
SELECT
    '69000000-0000-0000-0000-000000000002'::uuid,
    command.tenant_id,
    command.id,
    1,
    'jtt808',
    '{"message_id":"8801","channel_no":"CH1"}'::jsonb,
    'sent',
    '2026-07-05 10:22:02+08'::timestamptz,
    NOW()
FROM commands command
WHERE command.id = '69000000-0000-0000-0000-000000000001'
ON CONFLICT ON CONSTRAINT uq_command_attempts_command_attempt DO UPDATE
SET
    id = EXCLUDED.id,
    protocol = EXCLUDED.protocol,
    payload = EXCLUDED.payload,
    status = EXCLUDED.status,
    sent_at = EXCLUDED.sent_at;

INSERT INTO command_responses (
    id,
    tenant_id,
    command_id,
    attempt_id,
    response_type,
    payload,
    received_at
)
SELECT
    '69000000-0000-0000-0000-000000000003'::uuid,
    attempt.tenant_id,
    attempt.command_id,
    attempt.id,
    'ack',
    '{"result":"ok","media_object_pending":true}'::jsonb,
    '2026-07-05 10:22:05+08'::timestamptz
FROM command_attempts attempt
WHERE attempt.id = '69000000-0000-0000-0000-000000000002'
ON CONFLICT (id) DO UPDATE
SET
    attempt_id = EXCLUDED.attempt_id,
    response_type = EXCLUDED.response_type,
    payload = EXCLUDED.payload,
    received_at = EXCLUDED.received_at;

INSERT INTO places (
    id,
    tenant_id,
    org_id,
    name,
    place_type,
    position,
    coord_system,
    address,
    metadata,
    created_at,
    updated_at
)
SELECT
    place.id,
    tenant.id,
    place.org_id,
    place.name,
    place.place_type,
    ST_SetSRID(ST_MakePoint(place.lng, place.lat), 4326),
    'wgs84',
    place.address,
    jsonb_build_object('source', 'demo_seed_v2'),
    NOW(),
    NOW()
FROM tenants tenant
CROSS JOIN (
    VALUES
        ('6a000000-0000-0000-0000-000000000001'::uuid, '10000000-0000-0000-0000-000000000001'::uuid, '上海浦西配送仓', 'warehouse', 121.4480, 31.2100, '上海市徐汇区 demo warehouse'),
        ('6a000000-0000-0000-0000-000000000002'::uuid, '10000000-0000-0000-0000-000000000002'::uuid, '北京干线停车场', 'parking', 116.4070, 39.9050, '北京市朝阳区 demo parking')
) AS place(id, org_id, name, place_type, lng, lat, address)
WHERE tenant.slug = 'default'
ON CONFLICT (id) DO UPDATE
SET
    name = EXCLUDED.name,
    place_type = EXCLUDED.place_type,
    position = EXCLUDED.position,
    address = EXCLUDED.address,
    metadata = EXCLUDED.metadata,
    updated_at = NOW();

INSERT INTO unknown_devices (
    id,
    tenant_hint,
    protocol,
    identity_type,
    raw_value,
    normalized_value,
    first_seen_at,
    last_seen_at,
    seen_count,
    status,
    metadata,
    created_at,
    updated_at
)
SELECT
    '6b000000-0000-0000-0000-000000000001'::uuid,
    tenant.id,
    'jtt808',
    'terminal_id',
    'UNKNOWN-TEST-001',
    'UNKNOWN-TEST-001',
    '2026-07-05 10:10:00+08'::timestamptz,
    '2026-07-05 10:25:00+08'::timestamptz,
    4,
    'new',
    jsonb_build_object('source', 'demo_seed_v2', 'note', 'Unknown device quarantine sample'),
    NOW(),
    NOW()
FROM tenants tenant
WHERE tenant.slug = 'default'
ON CONFLICT (tenant_hint, protocol, identity_type, normalized_value)
WHERE tenant_hint IS NOT NULL
DO UPDATE
SET
    raw_value = EXCLUDED.raw_value,
    last_seen_at = EXCLUDED.last_seen_at,
    seen_count = EXCLUDED.seen_count,
    status = EXCLUDED.status,
    metadata = EXCLUDED.metadata,
    updated_at = NOW();

INSERT INTO unknown_device_observations (
    id,
    unknown_device_id,
    received_at,
    remote_addr,
    gateway_id,
    sample_payload,
    metadata,
    created_at
)
SELECT
    '6b000000-0000-0000-0000-000000000002'::uuid,
    unknown.id,
    '2026-07-05 10:25:00+08'::timestamptz,
    '10.0.0.88'::inet,
    'gateway-shanghai-1',
    '{"message_type":"location","lat":31.2201,"lng":121.4401,"speed":18.5}'::jsonb,
    jsonb_build_object('source', 'demo_seed_v2'),
    NOW()
FROM unknown_devices unknown
WHERE unknown.id = '6b000000-0000-0000-0000-000000000001'
ON CONFLICT (id) DO UPDATE
SET
    received_at = EXCLUDED.received_at,
    remote_addr = EXCLUDED.remote_addr,
    gateway_id = EXCLUDED.gateway_id,
    sample_payload = EXCLUDED.sample_payload,
    metadata = EXCLUDED.metadata;

INSERT INTO unknown_devices (
    id,
    tenant_hint,
    protocol,
    identity_type,
    raw_value,
    normalized_value,
    first_seen_at,
    last_seen_at,
    seen_count,
    status,
    metadata,
    created_at,
    updated_at
)
SELECT
    '6b000000-0000-0000-0000-000000000011'::uuid,
    tenant.id,
    'jtt808',
    'terminal_id',
    'UNKNOWN-CLAIM-001',
    'UNKNOWN-CLAIM-001',
    '2026-07-05 11:10:00+08'::timestamptz,
    '2026-07-05 11:25:00+08'::timestamptz,
    2,
    'new',
    jsonb_build_object('source', 'demo_seed_v2', 'note', 'Guided claim E2E sample'),
    NOW(),
    NOW()
FROM tenants tenant
WHERE tenant.slug = 'default'
ON CONFLICT (tenant_hint, protocol, identity_type, normalized_value)
WHERE tenant_hint IS NOT NULL
DO UPDATE
SET
    raw_value = EXCLUDED.raw_value,
    last_seen_at = EXCLUDED.last_seen_at,
    seen_count = EXCLUDED.seen_count,
    status = EXCLUDED.status,
    claimed_device_id = NULL,
    claimed_identity_id = NULL,
    claimed_by = NULL,
    claimed_at = NULL,
    metadata = EXCLUDED.metadata,
    updated_at = NOW();

INSERT INTO unknown_device_observations (
    id,
    unknown_device_id,
    received_at,
    remote_addr,
    gateway_id,
    sample_payload,
    metadata,
    created_at
)
SELECT
    '6b000000-0000-0000-0000-000000000012'::uuid,
    unknown.id,
    '2026-07-05 11:25:00+08'::timestamptz,
    '10.0.0.89'::inet,
    'gateway-shanghai-1',
    '{"message_type":"location","lat":31.2211,"lng":121.4411,"speed":12.5}'::jsonb,
    jsonb_build_object('source', 'demo_seed_v2'),
    NOW()
FROM unknown_devices unknown
WHERE unknown.id = '6b000000-0000-0000-0000-000000000011'
ON CONFLICT (id) DO UPDATE
SET
    received_at = EXCLUDED.received_at,
    remote_addr = EXCLUDED.remote_addr,
    gateway_id = EXCLUDED.gateway_id,
    sample_payload = EXCLUDED.sample_payload,
    metadata = EXCLUDED.metadata;

INSERT INTO accounts (
    id,
    tenant_id,
    username,
    password_hash,
    email,
    display_name,
    locale,
    timezone,
    status,
    metadata,
    created_at,
    updated_at
)
SELECT
    account.id,
    tenant.id,
    account.username,
    '$2a$10$R2yWYk2lc9nI1Pl931qKTe0IR3nClLdF66x7Z6c9Ng/LTzJpmhfyG',
    account.email,
    account.display_name,
    tenant.default_locale,
    tenant.default_timezone,
    'active',
    jsonb_build_object('source', 'demo_seed_v2', 'scope_demo', account.scope_demo),
    NOW(),
    NOW()
FROM tenants tenant
CROSS JOIN (
    VALUES
        ('70000000-0000-0000-0000-000000000001'::uuid, 'east_ops', 'east_ops@openfms.local', 'East Fleet Operator', 'east_org_scope'),
        ('70000000-0000-0000-0000-000000000002'::uuid, 'west_ops', 'west_ops@openfms.local', 'West Fleet Operator', 'west_org_scope'),
        ('70000000-0000-0000-0000-000000000003'::uuid, 'noscope', 'noscope@openfms.local', 'No Scope Demo User', 'no_scope')
) AS account(id, username, email, display_name, scope_demo)
WHERE tenant.slug = 'default'
ON CONFLICT (tenant_id, username) DO UPDATE
SET
    password_hash = EXCLUDED.password_hash,
    email = EXCLUDED.email,
    display_name = EXCLUDED.display_name,
    locale = EXCLUDED.locale,
    timezone = EXCLUDED.timezone,
    status = EXCLUDED.status,
    metadata = EXCLUDED.metadata,
    updated_at = NOW();

INSERT INTO account_roles (tenant_id, account_id, role_id, scope_type, scope_id, created_at)
SELECT
    account.tenant_id,
    account.id,
    role.id,
    'organization',
    scoped.scope_id,
    NOW()
FROM accounts account
JOIN tenants tenant ON tenant.id = account.tenant_id AND tenant.slug = 'default'
JOIN roles role ON role.tenant_uuid = tenant.id AND role.code = 'operator'
JOIN (
    VALUES
        ('east_ops', '10000000-0000-0000-0000-000000000001'::uuid),
        ('west_ops', '10000000-0000-0000-0000-000000000002'::uuid)
) AS scoped(username, scope_id) ON scoped.username = account.username
ON CONFLICT DO NOTHING;

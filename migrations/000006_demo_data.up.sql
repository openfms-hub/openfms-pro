INSERT INTO fleets (id, name, description, tenant_id, created_at, updated_at)
VALUES
    ('10000000-0000-0000-0000-000000000001', '上海城市配送车队', 'Demo fleet for local web validation', 'default', NOW(), NOW()),
    ('10000000-0000-0000-0000-000000000002', '北京干线运输车队', 'Demo fleet for local web validation', 'default', NOW(), NOW())
ON CONFLICT (id) DO UPDATE
SET name = EXCLUDED.name,
    description = EXCLUDED.description,
    updated_at = NOW();

INSERT INTO devices (id, imei, phone, protocol, name, status, tenant_id, created_at, updated_at)
VALUES
    ('20000000-0000-0000-0000-000000000001', 'DEMO-SH-001', '13800001001', 'jtt808', '沪A-1001 终端', 'online', 'default', NOW(), NOW()),
    ('20000000-0000-0000-0000-000000000002', 'DEMO-SH-002', '13800001002', 'jtt808', '沪A-1002 终端', 'online', 'default', NOW(), NOW()),
    ('20000000-0000-0000-0000-000000000003', 'DEMO-BJ-001', '13800002001', 'teltonika', '京B-2001 终端', 'offline', 'default', NOW(), NOW())
ON CONFLICT (imei) DO UPDATE
SET phone = EXCLUDED.phone,
    protocol = EXCLUDED.protocol,
    name = EXCLUDED.name,
    status = EXCLUDED.status,
    updated_at = NOW();

INSERT INTO vehicles (id, device_id, plate, model, fleet_id, tenant_id, created_at, updated_at)
VALUES
    ('30000000-0000-0000-0000-000000000001', '20000000-0000-0000-0000-000000000001', '沪A1001', '新能源厢式货车', '10000000-0000-0000-0000-000000000001', 'default', NOW(), NOW()),
    ('30000000-0000-0000-0000-000000000002', '20000000-0000-0000-0000-000000000002', '沪A1002', '冷链运输车', '10000000-0000-0000-0000-000000000001', 'default', NOW(), NOW()),
    ('30000000-0000-0000-0000-000000000003', '20000000-0000-0000-0000-000000000003', '京B2001', '重型牵引车', '10000000-0000-0000-0000-000000000002', 'default', NOW(), NOW())
ON CONFLICT (id) DO UPDATE
SET device_id = EXCLUDED.device_id,
    plate = EXCLUDED.plate,
    model = EXCLUDED.model,
    fleet_id = EXCLUDED.fleet_id,
    updated_at = NOW();

INSERT INTO geofences (id, name, geometry, tenant_id, created_at, updated_at)
VALUES
    (
        '40000000-0000-0000-0000-000000000001',
        '上海市中心配送区',
        ST_GeomFromText('POLYGON((121.38 31.18,121.56 31.18,121.56 31.30,121.38 31.30,121.38 31.18))', 4326),
        'default',
        NOW(),
        NOW()
    ),
    (
        '40000000-0000-0000-0000-000000000002',
        '北京五环示范区',
        ST_GeomFromText('POLYGON((116.25 39.82,116.55 39.82,116.55 40.02,116.25 40.02,116.25 39.82))', 4326),
        'default',
        NOW(),
        NOW()
    )
ON CONFLICT (id) DO UPDATE
SET name = EXCLUDED.name,
    geometry = EXCLUDED.geometry,
    updated_at = NOW();

INSERT INTO alerts (id, device_id, type, severity, detail, ts, acknowledged, tenant_id, created_at)
VALUES
    ('50000000-0000-0000-0000-000000000001', 'DEMO-SH-002', 'overspeed', 'warning', 'Speed exceeded demo threshold near Yan an elevated road', NOW() - INTERVAL '8 minutes', FALSE, 'default', NOW() - INTERVAL '8 minutes'),
    ('50000000-0000-0000-0000-000000000002', 'DEMO-BJ-001', 'offline', 'critical', 'Device has not reported telemetry for more than 30 minutes', NOW() - INTERVAL '25 minutes', FALSE, 'default', NOW() - INTERVAL '25 minutes')
ON CONFLICT (id) DO UPDATE
SET device_id = EXCLUDED.device_id,
    type = EXCLUDED.type,
    severity = EXCLUDED.severity,
    detail = EXCLUDED.detail,
    ts = EXCLUDED.ts,
    acknowledged = EXCLUDED.acknowledged,
    created_at = EXCLUDED.created_at;

INSERT INTO telemetry (device_id, ts, lat, lng, speed, heading, altitude, ignition, odometer, fuel_level, temperature, satellites, alarms, raw_protocol, tenant_id)
VALUES
    ('DEMO-SH-001', NOW() - INTERVAL '2 minutes', 31.2304, 121.4737, 42.5, 86, 8, TRUE, 12843.2, 72, 24.5, 11, NULL, 'demo', 'default'),
    ('DEMO-SH-002', NOW() - INTERVAL '3 minutes', 31.2147, 121.4486, 68.0, 120, 9, TRUE, 8472.5, 53, 3.2, 10, '[{"Type":1,"Severity":1,"Detail":"Demo overspeed"}]'::jsonb, 'demo', 'default'),
    ('DEMO-BJ-001', NOW() - INTERVAL '35 minutes', 39.9042, 116.4074, 0.0, 0, 12, FALSE, 54211.8, 41, 18.6, 8, NULL, 'demo', 'default')
ON CONFLICT DO NOTHING;

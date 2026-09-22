import assert from 'node:assert/strict';
import { setTimeout as delay } from 'node:timers/promises';

// Run only against the isolated lifecycle-review Compose project.
const base = process.env.CONSOLE_REVIEW_URL || 'http://simulator-console:8090';
const mode = process.argv[2] || 'prepare';
const device = '/api/devices/sim-001';
async function request(path, method = 'GET', body, expectedOK = true) {
  const response = await fetch(base + path, {
    method, headers: { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
    signal: AbortSignal.timeout(15000),
  });
  assert.equal(response.ok, expectedOK, `${method} ${path}: unexpected status ${response.status}`);
  return response.json();
}
async function events() { return (await request(device + '/events')).items; }
if (mode === 'prepare') {
  await request('/api/devices/generate', 'POST', {
    gateway_host: 'gateway', gateway_port: 7611, protocol: 'jtt808', count: 1,
    identity_start: '13800001002', report_interval_seconds: 1, scenario: 'shanghai-loop',
  });
  await request(device + '/connect', 'POST');
  const initial = await events();
  assert.ok(initial.some(e => e.message_id === '0x0102'), 'direct authentication missing');
  assert.ok(!initial.some(e => e.message_id === '0x0100'), 'credential cache was not reused');
  await request(device + '/start-reporting', 'POST');
  await delay(2200);
  assert.ok((await events()).filter(e => e.message_id === '0x0200').length >= 2);
} else if (mode === 'recovered') {
  const deadline = Date.now() + 45000;
  let restored;
  while (Date.now() < deadline) {
    restored = (await events()).findLast(e => e.summary === 'gateway reconnect succeeded');
    if (restored) break;
    await delay(250);
  }
  assert.ok(restored, 'automatic reconnect did not succeed');
  await delay(2500);
  const after = (await events()).filter(e => e.id > restored.id);
  assert.ok(after.filter(e => e.message_id === '0x0200').length >= 2, 'reporting did not continue after reconnect');
  assert.ok(!after.some(e => e.message_id === '0x0100'), 'reconnect unexpectedly registered');
} else if (mode === 'fault') {
  await request(device + '/stop-reporting', 'POST');
  await request(device + '/disconnect', 'POST');
  await request(device + '/faults', 'POST', { fault: 'bad_auth', enabled: true });
  const before = (await events()).at(-1)?.id || 0;
  await request(device + '/connect', 'POST', undefined, false);
  await delay(1500);
  const after = (await events()).filter(e => e.id > before);
  assert.ok(!after.some(e => e.message_id === '0x0200'), 'failed authentication emitted location');
  assert.equal(after.filter(e => e.message_id === '0x0102').length, 1, 'bad auth retried unexpectedly');
  await request(device + '/faults', 'POST', { fault: 'bad_auth', enabled: false });
  await request(device + '/connect', 'POST');
  await request(device + '/send-location', 'POST');
  await request(device + '/disconnect', 'POST');
} else {
  throw new Error('mode must be prepare, recovered or fault');
}
console.log(JSON.stringify({ passed: true, mode }));

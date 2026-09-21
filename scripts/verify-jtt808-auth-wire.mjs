#!/usr/bin/env node
// Independent wire probe: no imports from Gateway or Simulator code.
import net from 'node:net';
import assert from 'node:assert/strict';
import { randomInt } from 'node:crypto';

const host = process.env.JTT808_PROBE_HOST || '127.0.0.1';
const port = Number(process.env.JTT808_PROBE_PORT || 27611);
const identity = process.env.JTT808_PROBE_IDENTITY || `139${String(randomInt(100000000)).padStart(8, '0')}`;
const timeout = Number(process.env.JTT808_PROBE_TIMEOUT_MS || 3000);
assert.match(identity, /^\d{11,12}$/, 'probe identity must be 11 or 12 digits');
assert.ok(Number.isInteger(port) && port > 0 && port <= 65535, 'invalid port');
assert.ok(Number.isFinite(timeout) && timeout >= 100 && timeout <= 30000, 'invalid timeout');

function frame(messageID, sequence, body = Buffer.alloc(0), terminal = identity) {
  const header = Buffer.alloc(12);
  header.writeUInt16BE(messageID, 0);
  header.writeUInt16BE(body.length, 2);
  Buffer.from(terminal.padStart(12, '0'), 'hex').copy(header, 4);
  header.writeUInt16BE(sequence, 10);
  const data = Buffer.concat([header, body]);
  let checksum = 0;
  for (const byte of data) checksum ^= byte;
  const escaped = [0x7e];
  for (const byte of [...data, checksum]) {
    if (byte === 0x7e) escaped.push(0x7d, 0x02);
    else if (byte === 0x7d) escaped.push(0x7d, 0x01);
    else escaped.push(byte);
  }
  escaped.push(0x7e);
  return Buffer.from(escaped);
}

function decode(raw) {
  const data = [];
  for (let i = 0; i < raw.length; i++) {
    let byte = raw[i];
    if (byte === 0x7d) {
      const next = raw[++i];
      assert.ok(next === 1 || next === 2, 'invalid response escaping');
      byte = next === 1 ? 0x7d : 0x7e;
    }
    data.push(byte);
  }
  const bytes = Buffer.from(data);
  assert.ok(bytes.length >= 13, 'short response frame');
  assert.equal(bytes.reduce((sum, byte) => sum ^ byte, 0), 0, 'response checksum mismatch');
  assert.equal(bytes.readUInt16BE(2) & ~0x3ff, 0, 'unexpected response header flags');
  assert.equal((bytes.readUInt16BE(2) & 0x3ff) + 13, bytes.length, 'response body length mismatch');
  assert.equal(bytes.subarray(4, 10).toString('hex'), identity.padStart(12, '0'), 'response identity mismatch');
  return { messageID: bytes.readUInt16BE(0), body: bytes.subarray(12, -1) };
}

async function connect() {
  const socket = net.createConnection({ host, port });
  const queue = [];
  let pending;
  let ended = false;
  let active = false;
  let raw = [];
  const deliver = (item) => {
    if (pending) { const resolve = pending; pending = null; resolve(item); }
    else queue.push(item);
  };
  socket.on('data', (chunk) => {
    for (const byte of chunk) {
      if (byte === 0x7e) {
        if (active && raw.length) {
          try { deliver(decode(Buffer.from(raw))); }
          catch { deliver({ error: 'invalid response frame' }); }
        }
        active = true;
        raw = [];
      } else if (active) {
        raw.push(byte);
        if (raw.length > 4096) { deliver({ error: 'oversized response frame' }); socket.destroy(); }
      }
    }
  });
  socket.on('error', () => deliver({ error: 'socket error' }));
  socket.on('close', () => { ended = true; deliver({ closed: true }); });
  await new Promise((resolve, reject) => {
    const timer = setTimeout(() => { socket.destroy(); reject(new Error('connect timeout')); }, timeout);
    socket.once('connect', () => { clearTimeout(timer); resolve(); });
    socket.once('error', () => { clearTimeout(timer); reject(new Error('connect failed')); });
  });
  return {
    send: (data) => socket.write(data),
    close: () => socket.destroy(),
    receive: async () => {
      if (queue.length) return queue.shift();
      if (ended) return { closed: true };
      return new Promise((resolve) => {
        const timer = setTimeout(() => { pending = null; resolve({ timeout: true }); }, timeout);
        pending = (item) => { clearTimeout(timer); resolve(item); };
      });
    },
  };
}

async function ack(client, sequence, messageID, success) {
  const response = await client.receive();
  assert.equal(response.messageID, 0x8001, 'expected universal ACK');
  assert.equal(response.body.length, 5, 'invalid universal ACK size');
  assert.equal(response.body.readUInt16BE(0), sequence, 'ACK sequence mismatch');
  assert.equal(response.body.readUInt16BE(2), messageID, 'ACK target message mismatch');
  assert.equal(response.body[4] === 0, success, 'unexpected ACK result');
}

// Legacy 2013 registration: province/city, manufacturer, model, terminal, plate.
const registration = Buffer.alloc(37);
registration.writeUInt16BE(31, 0);
registration.writeUInt16BE(115, 2);
registration.write('OFMS1', 4, 'ascii');
registration.write('WIRE-PROBE', 9, 'ascii');
registration.write('PROBE01', 29, 'ascii');
registration[36] = 1;
const registrationBody = Buffer.concat([registration, Buffer.from('TEST-PROBE')]);
const checks = [];
const connections = [];
async function trackedConnect() { const c = await connect(); connections.push(c); return c; }

try {
  if (process.env.JTT808_PROBE_HANDSHAKE_TIMEOUT === '1') {
    const silent = await trackedConnect();
    assert.ok((await silent.receive()).closed, 'silent handshake must close before probe timeout');
    checks.push('silent_handshake_timeout');
    const partial = await trackedConnect();
    partial.send(Buffer.from([0x7e, 0x01, 0x00]));
    assert.ok((await partial.receive()).closed, 'partial handshake must close before probe timeout');
    checks.push('partial_handshake_timeout');
  }
  let initial = await trackedConnect();
  initial.send(frame(0x0100, 0x17e, registrationBody));
  const registered = await initial.receive();
  assert.equal(registered.messageID, 0x8100, 'registration response missing');
  assert.ok(registered.body.length >= 4, 'registration did not return a credential; use a fresh probe identity');
  assert.equal(registered.body.readUInt16BE(0), 0x17e, 'registration ACK sequence mismatch');
  assert.equal(registered.body[2], 0, 'registration rejected; isolated stack must explicitly allow registration');
  const credential = registered.body.subarray(3);
  assert.ok(credential.length > 0 && credential.length <= 255, 'invalid credential length');
  initial.send(frame(0x0102, 0x27c, Buffer.from('wrong-credential-after-registration')));
  await ack(initial, 0x27c, 0x0102, false);
  checks.push('wrong_auth_after_registration_rejected');
  initial.close();
  initial = await trackedConnect();
  initial.send(frame(0x0102, 0x27d, credential));
  await ack(initial, 0x27d, 0x0102, true);
  checks.push('registration_and_authentication');

  const invalid = await trackedConnect();
  invalid.send(frame(0x0102, 0x33, Buffer.from('intentionally-invalid-probe-credential')));
  await ack(invalid, 0x33, 0x0102, false);
  initial.send(frame(0x0002, 0x34));
  await ack(initial, 0x34, 0x0002, true);
  checks.push('bad_auth_rejected_without_evicting_valid_session');

  const duplicate = await trackedConnect();
  duplicate.send(frame(0x0100, 0x35, registrationBody));
  const refused = await duplicate.receive();
  assert.equal(refused.messageID, 0x8100, 'duplicate registration response missing');
  assert.equal(refused.body.length, 3, 'duplicate registration disclosed credential');
  assert.equal(refused.body.readUInt16BE(0), 0x35, 'duplicate registration sequence mismatch');
  assert.equal(refused.body[2], 3, 'expected terminal already registered');
  checks.push('duplicate_registration_does_not_disclose_or_replace_credential');

  initial.close();
  const reconnected = await trackedConnect();
  reconnected.send(frame(0x0102, 0x36, credential));
  await ack(reconnected, 0x36, 0x0102, true);
  reconnected.send(frame(0x0002, 0x37));
  await ack(reconnected, 0x37, 0x0002, true);
  checks.push('direct_authentication_reconnect');

  const otherIdentity = identity.slice(0, -1) + (identity.endsWith('9') ? '8' : '9');
  reconnected.send(frame(0x0002, 0x38, Buffer.alloc(0), otherIdentity));
  const changed = await reconnected.receive();
  assert.ok(changed.closed, 'identity change must close connection without successful ACK');
  checks.push('post_auth_identity_change_rejected');
  console.log(JSON.stringify({ passed: true, host, port, identity, checks }, null, 2));
} catch (error) {
  // Assertion objects can include received credential bytes; print only the safe message.
  console.error(JSON.stringify({ passed: false, host, port, identity, checks, error: error.message.split('\n')[0] }));
  process.exitCode = 1;
} finally {
  for (const connection of connections) connection.close();
}

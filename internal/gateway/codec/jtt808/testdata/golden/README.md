# JT/T 808 Golden Fixture Rules

This directory stores short, reviewable JT/T 808 wire fixtures used by codec regression tests.

## Naming

Use:

```text
<source>-<profile>-<message-id>-<purpose>.json
```

Examples:

```text
openfms-synthetic-legacy-0200-location-alarm.json
vendor-redacted-2019-0102-authentication.json
```

Names must not contain a customer, vehicle, driver, SIM, IMEI, plate, or production device identifier.

## Required Metadata

Every JSON fixture must include:

- a stable `name` matching the filename;
- `origin`, using `openfms_synthetic` or an approved redacted source label;
- a header `profile`, direction, and expected decoded fields;
- a `redaction` statement;
- the complete framed `wire_hex`, including `0x7e` delimiters.

## Redaction

Before archiving a real device sample:

1. Obtain permission to retain and test the sample.
2. Replace terminal phone, terminal ID, IMEI, plate, authentication token, server address, coordinates, and customer-specific payload values.
3. Recalculate body length, checksum, and escaping after redaction.
4. Verify that the redacted sample still reproduces the intended compatibility behavior.
5. Record only a generic vendor/model/firmware compatibility note in `docs/protocols/jtt808/`; keep customer names and secrets out of Git.

Do not commit packet captures, unredacted binary dumps, credentials, complete standard examples, or copyrighted standard tables. If a sample cannot be safely redacted, retain only a hash and a written reproduction recipe outside this directory.

## Test Contract

Fixtures are immutable regression inputs. A behavior change must update code and expectations in review; tests must never regenerate fixtures at runtime. Malformed-frame cases may be constructed in Go when the corruption itself is the behavior under test.

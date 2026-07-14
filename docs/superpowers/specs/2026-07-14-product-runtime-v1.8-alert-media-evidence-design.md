# Product Runtime v1.8: Alert Media Evidence MVP Design

Date: 2026-07-14

## 1. Background

Product Runtime v1.6 established the alert disposition workflow. Product Runtime v1.7 connected alerts to asset and device runtime context, map focus, and track focus.

Long-term media architecture is defined by [`OpenFMS 视频与多媒体蓝图 v1`](../../video-media-blueprint-v1.md). This v1.8 design implements only its alert-evidence MVP slice.

The next product gap is evidence. An operator can currently see that an alert has a media hint, but cannot inspect a useful evidence record. The Web alert drawer still presents media as a placeholder-oriented list.

OpenFMS already has enough data-model foundation to close a small, useful media loop:

- `media_channels` models MDVR and Dashcam channels.
- `media_objects` links media to tenants, assets, devices, drivers, events, alerts, and channels.
- Demo seed v2 contains two MDVR media channels and one alert-linked clip.
- Alert detail repository code already loads lightweight media hints.
- Device detail already exposes generic device components, including media-channel components.

Therefore v1.8 should use the existing model instead of introducing a new media platform or new infrastructure.

## 2. Goal

Product Runtime v1.8 should turn alert media from a placeholder into an inspectable evidence experience:

> An operator can open an alert, understand which media evidence is linked to it, inspect the channel and capture context, preview supported demo evidence, and continue to the related asset, device, map, or track without leaving the alert investigation flow.

The release should also make MDVR media channels visible as first-class device context.

## 3. Recommended Product Name

English:

> Product Runtime v1.8: Alert Media Evidence MVP

Chinese:

> v1.8 告警媒体证据 MVP

## 4. Verified Current Baseline

The design is based on the current repository state, not on future blueprint assumptions.

| Area | Current state before v1.8 |
|---|---|
| Database | `media_channels`, `media_objects`, and `media_streams` already exist in migration `000014` |
| Demo data | Demo seed v2 has CH1/CH2 media channels and one alert-linked `clip` object |
| Alert repository | Alert detail loads `media_type`, `channel_no`, and a synthetic `available` status |
| Alert API | Alert detail exposes `media_hints`, not full media evidence records |
| Alert Web | Evidence section lists hints or displays an event-video placeholder |
| Device Web | Device detail displays generic components but not a dedicated media-channel section |
| Storage runtime | Standard Docker deployment does not currently include an object-storage service |
| Video runtime | No live stream orchestration, transcoding, recording search, or signed-URL service exists |

## 5. Product Workflow

```mermaid
flowchart LR
  Alert["告警详情"] --> Evidence["媒体证据列表"]
  Evidence --> Inspect["查看证据元数据 / 支持的预览"]
  Inspect --> Channel["设备与视频通道"]
  Alert --> Asset["资产详情"]
  Alert --> Device["设备详情"]
  Alert --> Map["告警位置 / 资产地图"]
  Alert --> Track["告警时段轨迹"]
  Device --> Channels["MDVR 媒体通道"]
```

The operator should be able to answer:

- Is media evidence attached to this alert?
- Is it a snapshot, clip, video, audio item, or generic evidence object?
- Which device and channel produced it?
- When did capture start and end, and what is its duration?
- Is preview available in this deployment?
- How does the evidence relate to the alert, asset, device, and event?

## 6. Scope

### 6.1 Rich Alert Media Evidence Contract

Replace lightweight alert `media_hints` with a richer evidence contract backed by `media_objects` and `media_channels`.

Recommended response shape:

```json
{
  "id": "uuid",
  "media_type": "clip",
  "channel": {
    "id": "uuid",
    "channel_no": "CH1",
    "name": "Front Camera",
    "channel_type": "front_camera",
    "status": "active"
  },
  "started_at": "2026-07-05T02:19:50Z",
  "ended_at": "2026-07-05T02:20:20Z",
  "duration_seconds": 30,
  "preview": {
    "status": "available",
    "kind": "image",
    "url": "/api/media/uuid/preview"
  },
  "metadata": {
    "codec": "h264",
    "resolution": "1080p"
  }
}
```

Contract rules:

- The API must expose a stable media ID and normalized fields.
- The API must not expose raw storage credentials or convert `storage_uri` directly into a browser URL.
- `preview.status` must be explicit: `available`, `unavailable`, or `unsupported`.
- `preview.kind` may be `image`, `video`, `audio`, or `none`.
- Missing channel, timing, or metadata values are valid and must not break alert detail.
- Existing `media_hints` may remain temporarily for compatibility, but the Web should prefer the rich evidence collection.

### 6.2 Media Metadata Endpoint

Add a focused read-only media endpoint rather than a full media CRUD module.

Recommended P0 endpoints:

```text
GET /api/media/{id}
GET /api/media/{id}/preview
```

Responsibilities:

- `GET /api/media/{id}` returns normalized metadata and relationship context.
- `GET /api/media/{id}/preview` serves only supported, trusted preview content.
- Both endpoints enforce tenant and organization scope through the linked alert, asset, or device.
- A caller must not gain access merely by knowing a media UUID.
- Range streaming, transcoding, upload, delete, and media mutation APIs are outside v1.8.

The preview endpoint should have a deliberately small P0 implementation. It may serve a repository-owned demo snapshot or other explicitly configured local preview. It must not fetch arbitrary remote URLs supplied through `storage_uri`.

### 6.3 Alert Evidence UI

Upgrade the alert detail drawer evidence section from hints to evidence items.

Each item should show:

- Media type.
- Channel name and channel number.
- Capture start/end time and duration.
- Preview availability.
- A thumbnail or compact preview when supported.
- An explicit unavailable/unsupported state when content cannot be previewed.
- A focused inspect action that does not make the already-long alert drawer unmanageable.

The alert drawer should remain the investigation workspace. v1.8 should not add a top-level Media navigation item.

### 6.4 Device Media Channel Context

Device detail should gain a dedicated media-channel section for MDVR and Dashcam devices.

Recommended fields:

- Channel number.
- Channel name.
- Channel type.
- Channel status.
- Related component name when available.

This section complements, rather than replaces, the generic device-component table. Components describe the physical/logical device composition; media channels describe media capture channels and their operational state.

### 6.5 Asset And Event Relationships

The media contract should preserve links to asset, device, event, alert, driver, and channel when present. In v1.8:

- Alert detail is the primary media entry point.
- Device detail exposes channel context.
- Asset detail may show a compact count or latest-evidence summary only if it can reuse the same contract without expanding scope.
- A standalone asset media timeline is deferred.

### 6.6 Demo Evidence

The Docker demo must provide one deterministic, inspectable evidence example linked to the existing demo alert and MDVR channel.

Recommended baseline:

- Keep the existing alert-linked clip metadata.
- Add one small repository-owned preview image representing the event evidence.
- Map the demo media object to that trusted preview through explicit metadata or a controlled demo storage mapping.
- Do not require MinIO, S3, FFmpeg, a media server, or network downloads.
- Keep demo evidence clearly synthetic and non-sensitive.

The demo must also contain at least one evidence item whose preview is unavailable, so the UI's degraded state is testable.

## 7. Storage And Deployment Direction

OpenFMS is primarily downloaded and self-hosted by organizations. v1.8 must preserve the simple Docker deployment principle.

P0 storage rules:

- Media bytes stay outside PostgreSQL.
- PostgreSQL stores metadata and `storage_uri` only.
- The standard Docker profile does not add mandatory object storage.
- The backend owns authorization and preview resolution.
- Demo preview assets may be repository-owned and served locally.
- Production object storage adapters and signed URLs are future extensions.

The design must not make `s3://`, `file://`, or arbitrary `http(s)://` URIs directly accessible to the browser. A storage adapter boundary can be introduced later when real deployments require S3-compatible storage.

## 8. Tenant, Organization, And Permission Rules

Media evidence inherits business visibility; it does not create a new broad visibility path.

Rules:

- Tenant isolation is mandatory on every media query.
- Tenant-scope users may see media linked to visible tenant resources, including resources without organization ownership where existing scope rules allow it.
- Organization-scope users may see media only when its linked alert, asset, or device is inside their effective organization scope.
- No valid scope means no business media visibility.
- v1.8 should reuse existing `alert:read`, `asset:read`, and `device:read` semantics for contextual evidence access.
- New `media:read` permission is deferred until a standalone media module or broader media search exists.

When a media object has several relationships, access should be granted only when at least one authoritative business parent is visible and all tenant IDs are consistent. Repository queries should prefer explicit joins over post-query filtering.

## 9. API And Repository Direction

Recommended repository changes:

- Replace or extend `AlertMediaHint` with `AlertMediaEvidence`.
- Query stable media IDs, timestamps, duration, safe metadata, and media-channel fields.
- Add a scoped media repository for metadata and controlled preview lookup.
- Keep alert detail loading bounded, ordered newest first, and limited to a small number of evidence items.
- Return empty arrays rather than `null` for evidence collections.

Recommended API behavior:

- Alert detail adds `media_evidence`.
- Existing `media_hints` remains during v1.8 compatibility if current clients depend on it.
- Media metadata uses the standard response envelope and stable error codes.
- Out-of-scope and nonexistent media IDs should follow the existing non-disclosure behavior used by protected resources.

No migration is expected unless implementation discovers a concrete missing constraint or field. Existing media tables are sufficient for the v1.8 MVP.

## 10. Web Direction

v1.8 should refine existing workspaces rather than create a new application shell.

Primary pages:

- Alert detail drawer: rich evidence cards and preview state.
- Device detail: dedicated media-channel section.
- Asset detail: optional compact evidence summary only.

UX requirements:

- Long evidence content must not hide drawer close/actions.
- Evidence metadata must remain scannable without nested cards.
- Preview failure must degrade to metadata, not fail the whole alert drawer.
- English and Chinese labels must be complete.
- Loading, empty, unavailable, unsupported, and error states must be distinct.

## 11. Explicit Non-Goals

v1.8 does not implement:

- Live video streaming.
- JT/T 1078 media transport completion.
- Multi-channel live preview grids.
- Video transcoding or FFmpeg pipelines.
- Recording search across devices and time ranges.
- Media upload, deletion, retention, or legal-hold workflows.
- Mandatory MinIO, S3, Kafka, NATS, or a dedicated media server.
- Full media center navigation.
- ADAS/DMS algorithm management.
- Driver behavior scoring.
- Multi-device telemetry source policy.
- Gateway operations console.

## 12. Testing And Verification

v1.8 follows the established Docker-first release gate.

Required verification layers:

1. Repository tests for scoped media evidence queries and missing relationships.
2. Handler tests for alert `media_evidence`, media metadata, preview authorization, and non-disclosure behavior.
3. Web unit tests for evidence cards, preview states, channel section, empty state, and preview failure.
4. Web build.
5. Docker rebuild without introducing new mandatory services.
6. E2E covering alert evidence inspection and device channel context.
7. Developer browser acceptance in Chinese and English.
8. Product-owner manual acceptance.

The E2E path should use deterministic demo IDs or discover the seeded alert through stable attributes. It must not depend on external object storage or external network access.

## 13. Acceptance Criteria

v1.8 is complete when:

- Alert detail returns rich media evidence records rather than only hints.
- An operator can inspect media type, channel, timing, duration, and preview status.
- Supported demo evidence renders a real preview.
- Unsupported or unavailable content shows a clear degraded state.
- Device detail shows media channels separately from generic components.
- Tenant and organization scope are enforced for metadata and preview endpoints.
- The Docker demo remains self-contained and requires no local Go installation.
- No new mandatory infrastructure is added.
- Automated verification and both developer and product-owner manual acceptance are recorded in `docs/product-runtime-v1.8-status.md`.

## 14. Risks And Controls

### 14.1 Accidental Storage Credential Exposure

Control: never return raw storage credentials or treat `storage_uri` as a public URL. Resolve previews through a controlled backend boundary.

### 14.2 Scope Leakage Through Media UUIDs

Control: scope media queries through tenant and authoritative linked business resources; use non-disclosing not-found behavior.

### 14.3 Turning v1.8 Into A Video Platform

Control: keep the release read-only and alert-centered. Live streams, recording search, uploads, and transcoding remain explicit non-goals.

### 14.4 Demo-Only Architecture Leaking Into Production

Control: isolate repository-owned demo preview resolution behind the same safe preview contract. Do not make demo URI rules the general production storage API.

### 14.5 Alert Drawer Length Regression

Control: use compact evidence rows/cards and a focused preview surface; keep close and workflow actions reachable at all viewport sizes.

## 15. Sequencing Recommendation

Recommended implementation order:

1. Rich repository and API evidence contract.
2. Scoped media metadata and preview boundary.
3. Alert evidence UI.
4. Device media-channel context.
5. Deterministic demo evidence.
6. E2E, Docker rebuild, developer acceptance, and product-owner acceptance.

Gateway operations should be considered for v1.9. Multi-device telemetry source policy should remain later until the single-device and evidence workflows have real deployment feedback.

## 16. Conclusion

v1.8 should connect existing media data to the alert investigation workflow without prematurely building a full video platform.

This direction is valuable because it:

- Extends the already-complete alert and runtime workflows.
- Uses existing schema and demo data.
- Gives MDVR and Dashcam deployments visible product value.
- Preserves the lightweight self-hosted architecture.
- Creates a clean boundary for future object storage, event video, and live-stream work.

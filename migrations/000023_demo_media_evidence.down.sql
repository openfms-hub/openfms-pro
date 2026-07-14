DELETE FROM media_objects
WHERE id = '68000000-0000-0000-0000-000000000002'::uuid;

UPDATE media_objects
SET metadata = metadata - 'preview_uri' - 'preview_kind'
WHERE id = '68000000-0000-0000-0000-000000000001'::uuid;

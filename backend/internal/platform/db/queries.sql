-- name: GetDocument :one
SELECT id::text,owner_id::text,COALESCE(application_id::text,'')::text AS application_id,name,kind,mime,size,status,upload_state,storage_key,wrapped_key,error,created_at FROM documents WHERE id=sqlc.arg(id)::text::uuid AND owner_id=sqlc.arg(owner_id)::text::uuid AND deleted_at IS NULL;

-- name: ListDocuments :many
SELECT d.id::text AS id,d.name,d.kind,d.mime,d.size,d.status,d.upload_state,d.error,d.created_at,EXISTS(SELECT 1 FROM certifications c WHERE c.document_id=d.id) AS certified FROM documents d WHERE d.owner_id=sqlc.arg(id)::text::uuid AND d.deleted_at IS NULL ORDER BY d.created_at DESC;

-- name: GetApplication :one
SELECT id::text,owner_id::text,program_id::text,status,submitted_at,official_reference,created_at FROM applications WHERE id=sqlc.arg(id)::text::uuid AND owner_id=sqlc.arg(owner_id)::text::uuid;

-- name: GetProfile :one
SELECT data,step,completed,updated_at FROM profiles WHERE owner_id=sqlc.arg(id)::text::uuid;

-- name: SaveProfile :exec
INSERT INTO profiles(owner_id,data,step,completed) VALUES(sqlc.arg(owner_id)::text::uuid,sqlc.arg(data)::jsonb,sqlc.arg(step)::integer,sqlc.arg(completed)::boolean) ON CONFLICT(owner_id) DO UPDATE SET data=EXCLUDED.data,step=EXCLUDED.step,completed=EXCLUDED.completed,updated_at=now();

-- name: Catalog :many
SELECT p.id::text AS id,p.title,p.description,p.degree,p.language,p.deadline,p.is_demo,u.name AS university,c.name AS country,c.code AS country_code FROM programs p JOIN universities u ON u.id=p.university_id JOIN countries c ON c.id=u.country_id WHERE (sqlc.arg(search)::text='' OR to_tsvector('simple',p.title::text || ' ' || p.description::text) @@ plainto_tsquery('simple',sqlc.arg(search)::text)) AND (sqlc.arg(country)::text='' OR c.code=sqlc.arg(country)::text) AND (sqlc.arg(degree)::text='' OR p.degree=sqlc.arg(degree)::text) AND (sqlc.arg(language)::text='' OR p.language=sqlc.arg(language)::text) ORDER BY CASE WHEN sqlc.arg(sort)::text='deadline' THEN p.deadline END ASC NULLS LAST,p.created_at DESC,p.id LIMIT sqlc.arg(page_size)::int OFFSET sqlc.arg(page_offset)::int;

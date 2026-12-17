-- +goose Up
CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE TABLE accounts (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), email text NOT NULL UNIQUE,
 password_hash text NOT NULL, name text NOT NULL,
 role text NOT NULL DEFAULT 'applicant' CHECK(role IN ('applicant','manager','doc_specialist','admin')),
 totp_secret text, created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE sessions (
 token_hash text PRIMARY KEY, owner_id uuid NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
 csrf_token text NOT NULL, expires_at timestamptz NOT NULL
);
CREATE INDEX sessions_owner ON sessions(owner_id);
CREATE TABLE password_resets(token_hash text PRIMARY KEY, owner_id uuid NOT NULL REFERENCES accounts(id), expires_at timestamptz NOT NULL);
CREATE TABLE consents(id uuid PRIMARY KEY DEFAULT gen_random_uuid(), owner_id uuid NOT NULL REFERENCES accounts(id), kind text NOT NULL CHECK(kind IN ('personal_data','ai')), granted_at timestamptz NOT NULL DEFAULT now(), revoked_at timestamptz);
CREATE INDEX consents_owner ON consents(owner_id,kind);
CREATE TABLE data_deletion_requests(id uuid PRIMARY KEY DEFAULT gen_random_uuid(), owner_id uuid NOT NULL REFERENCES accounts(id), status text NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','completed')), created_at timestamptz NOT NULL DEFAULT now());
CREATE TABLE profiles(owner_id uuid PRIMARY KEY REFERENCES accounts(id), data jsonb NOT NULL DEFAULT '{}', step integer NOT NULL DEFAULT 1 CHECK(step BETWEEN 1 AND 5), completed boolean NOT NULL DEFAULT false, updated_at timestamptz NOT NULL DEFAULT now());
CREATE TABLE countries(id uuid PRIMARY KEY DEFAULT gen_random_uuid(), code text NOT NULL UNIQUE, name jsonb NOT NULL, is_demo boolean NOT NULL DEFAULT true);
CREATE TABLE universities(id uuid PRIMARY KEY DEFAULT gen_random_uuid(), country_id uuid NOT NULL REFERENCES countries(id), name jsonb NOT NULL, is_demo boolean NOT NULL DEFAULT true);
CREATE TABLE programs(id uuid PRIMARY KEY DEFAULT gen_random_uuid(), university_id uuid NOT NULL REFERENCES universities(id), title jsonb NOT NULL, description jsonb NOT NULL, degree text NOT NULL, language text NOT NULL, deadline date, is_demo boolean NOT NULL DEFAULT true, created_at timestamptz NOT NULL DEFAULT now());
CREATE INDEX programs_search ON programs USING gin(to_tsvector('simple',title::text || ' ' || description::text));
CREATE TABLE favorites(owner_id uuid NOT NULL REFERENCES accounts(id), program_id uuid NOT NULL REFERENCES programs(id), PRIMARY KEY(owner_id,program_id));
CREATE TABLE applications(id uuid PRIMARY KEY DEFAULT gen_random_uuid(), owner_id uuid NOT NULL REFERENCES accounts(id), program_id uuid NOT NULL REFERENCES programs(id), status text NOT NULL DEFAULT 'draft' CHECK(status IN ('draft','documents_required','ready','review','submitted','additional_documents_requested','accepted','rejected','enrolled','withdrawn')), submitted_at timestamptz, official_reference text, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now());
CREATE INDEX applications_owner ON applications(owner_id);
CREATE TABLE application_events(id uuid PRIMARY KEY DEFAULT gen_random_uuid(), application_id uuid NOT NULL REFERENCES applications(id), from_status text NOT NULL, to_status text NOT NULL, actor_id uuid REFERENCES accounts(id), actor_role text NOT NULL, comment text NOT NULL DEFAULT '', created_at timestamptz NOT NULL DEFAULT now());
CREATE TABLE documents(id uuid PRIMARY KEY DEFAULT gen_random_uuid(), owner_id uuid NOT NULL REFERENCES accounts(id), application_id uuid REFERENCES applications(id), name text NOT NULL, kind text NOT NULL CHECK(kind IN ('passport','education','transcript','language','other')), mime text NOT NULL DEFAULT '', size bigint NOT NULL DEFAULT 0, status text NOT NULL DEFAULT 'checking' CHECK(status IN ('checking','uploaded','translating','translated','in_review','needs_correction','approved','certified')), upload_state text NOT NULL DEFAULT 'pending' CHECK(upload_state IN ('pending','queued','complete','failed')), storage_key text NOT NULL, wrapped_key bytea, error text NOT NULL DEFAULT '', deleted_at timestamptz, created_at timestamptz NOT NULL DEFAULT now());
CREATE INDEX documents_owner ON documents(owner_id) WHERE deleted_at IS NULL;
CREATE TABLE document_events(id uuid PRIMARY KEY DEFAULT gen_random_uuid(), document_id uuid NOT NULL REFERENCES documents(id), from_status text NOT NULL, to_status text NOT NULL, actor_id uuid REFERENCES accounts(id), actor_role text NOT NULL, comment text NOT NULL DEFAULT '', created_at timestamptz NOT NULL DEFAULT now());
CREATE TABLE certifications(id uuid PRIMARY KEY DEFAULT gen_random_uuid(), document_id uuid NOT NULL UNIQUE REFERENCES documents(id), confirmed_by uuid NOT NULL REFERENCES accounts(id), reference text NOT NULL CHECK(length(reference)>0), comment text NOT NULL, confirmed_at timestamptz NOT NULL DEFAULT now());
CREATE TABLE document_access(token_hash text PRIMARY KEY, document_id uuid NOT NULL REFERENCES documents(id), owner_id uuid NOT NULL REFERENCES accounts(id), disposition text NOT NULL CHECK(disposition IN ('inline','attachment')), expires_at timestamptz NOT NULL);
CREATE TABLE translations(id uuid PRIMARY KEY DEFAULT gen_random_uuid(), document_id uuid NOT NULL REFERENCES documents(id), owner_id uuid NOT NULL REFERENCES accounts(id), language text NOT NULL CHECK(language IN ('ru','en','ar')), content jsonb NOT NULL, is_demo boolean NOT NULL DEFAULT true, created_at timestamptz NOT NULL DEFAULT now());
CREATE INDEX translations_owner ON translations(owner_id,document_id);
CREATE TABLE notifications(id uuid PRIMARY KEY DEFAULT gen_random_uuid(), owner_id uuid NOT NULL REFERENCES accounts(id), kind text NOT NULL, payload jsonb NOT NULL DEFAULT '{}', read_at timestamptz, created_at timestamptz NOT NULL DEFAULT now());
CREATE TABLE notification_settings(owner_id uuid PRIMARY KEY REFERENCES accounts(id), frequency text NOT NULL DEFAULT 'daily' CHECK(frequency IN ('instant','daily','weekly')), email boolean NOT NULL DEFAULT true);
CREATE TABLE plans(id uuid PRIMARY KEY DEFAULT gen_random_uuid(), code text NOT NULL UNIQUE, title jsonb NOT NULL, description jsonb NOT NULL, price numeric CHECK(price>=0), currency text NOT NULL DEFAULT 'USD');
CREATE TABLE plan_requests(id uuid PRIMARY KEY DEFAULT gen_random_uuid(), owner_id uuid NOT NULL REFERENCES accounts(id), plan_id uuid NOT NULL REFERENCES plans(id), created_at timestamptz NOT NULL DEFAULT now());
CREATE TABLE support_tickets(id uuid PRIMARY KEY DEFAULT gen_random_uuid(), owner_id uuid NOT NULL REFERENCES accounts(id), subject text NOT NULL, message text NOT NULL, status text NOT NULL DEFAULT 'open' CHECK(status IN ('open','in_progress','resolved')), created_at timestamptz NOT NULL DEFAULT now());
CREATE TABLE internal_comments(id uuid PRIMARY KEY DEFAULT gen_random_uuid(), owner_id uuid NOT NULL REFERENCES accounts(id), actor_id uuid NOT NULL REFERENCES accounts(id), content text NOT NULL, created_at timestamptz NOT NULL DEFAULT now());
CREATE TABLE staff_tasks(id uuid PRIMARY KEY DEFAULT gen_random_uuid(), owner_id uuid NOT NULL REFERENCES accounts(id), assigned_to uuid NOT NULL REFERENCES accounts(id), title text NOT NULL, done boolean NOT NULL DEFAULT false, created_at timestamptz NOT NULL DEFAULT now());
CREATE TABLE audit_log(id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, actor_id uuid REFERENCES accounts(id), action text NOT NULL, object_id text NOT NULL, ip text NOT NULL DEFAULT '', created_at timestamptz NOT NULL DEFAULT now());
CREATE INDEX audit_created ON audit_log(created_at DESC);

-- +goose Down
DROP TABLE audit_log,staff_tasks,internal_comments,support_tickets,plan_requests,plans,notification_settings,notifications,translations,document_access,certifications,document_events,documents,application_events,applications,favorites,programs,universities,countries,profiles,data_deletion_requests,consents,password_resets,sessions,accounts;

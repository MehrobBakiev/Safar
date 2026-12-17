-- +goose Up
CREATE TABLE application_documents(application_id uuid NOT NULL REFERENCES applications(id) ON DELETE CASCADE, document_id uuid NOT NULL REFERENCES documents(id) ON DELETE CASCADE, PRIMARY KEY(application_id,document_id));
CREATE INDEX application_documents_document ON application_documents(document_id);
INSERT INTO application_documents(application_id,document_id) SELECT application_id,id FROM documents WHERE application_id IS NOT NULL;

-- +goose Down
DROP TABLE application_documents;

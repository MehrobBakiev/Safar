package processing

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"io"
	"net"
	"net/http"
	"safar/internal/documents"
	"safar/internal/notifications"
	"safar/internal/platform/config"
	"safar/internal/platform/crypto"
	"safar/internal/platform/queue"
	"safar/internal/platform/storage"
	"safar/internal/staff"
	"safar/internal/translation"
	"time"
)

type Processor struct {
	Documents     *documents.Service
	Translations  *translation.Service
	Notifications *notifications.Repository
	Notifier      notifications.Notifier
	Storage       *storage.Store
	Config        config.Config
}

func (p *Processor) Handle(ctx context.Context, a queue.Args) error {
	switch a.Action {
	case "validate", "validate_document":
		return p.validate(ctx, a)
	case "translate":
		e := p.Translations.Process(ctx, a.ID, a.OwnerID, a.Payload["language"])
		if errors.Is(e, pgx.ErrNoRows) {
			return nil
		}
		return e
	case "delete":
		if e := p.Storage.Delete(ctx, "incoming/"+a.Payload["key"]); e != nil {
			return e
		}
		return p.Storage.Delete(ctx, "encrypted/"+a.Payload["key"])
	case "notify":
		tx, e := p.Notifications.Pool.Begin(ctx)
		if e != nil {
			return e
		}
		defer func() { _ = tx.Rollback(ctx) }()
		n := notifications.Notification{OwnerID: a.OwnerID, Kind: a.Payload["kind"], Payload: a.Payload}
		if e = p.Notifications.Create(ctx, tx, n); e != nil {
			return e
		}
		if e = tx.Commit(ctx); e != nil {
			return e
		}
		return p.Notifier.Send(ctx, n)
	}
	return fmt.Errorf("unknown job action %q", a.Action)
}
func Detect(data []byte) (string, bool) {
	mime := http.DetectContentType(data)
	switch mime {
	case "application/pdf":
		return mime, bytes.HasPrefix(data, []byte("%PDF-"))
	case "image/jpeg":
		return mime, len(data) > 3 && data[0] == 0xff && data[1] == 0xd8 && data[2] == 0xff
	case "image/png":
		return mime, bytes.HasPrefix(data, []byte{137, 80, 78, 71, 13, 10, 26, 10})
	}
	return mime, false
}
func (p *Processor) validate(ctx context.Context, a queue.Args) error {
	d, e := p.Documents.Repo.Get(ctx, a.ID, a.OwnerID)
	if errors.Is(e, pgx.ErrNoRows) {
		return nil
	}
	if e != nil {
		return e
	}
	if d.UploadState == "complete" || d.UploadState == "failed" {
		return nil
	}
	data, e := p.Storage.Read(ctx, "incoming/"+d.StorageKey, p.Config.MaxUpload+1)
	if e != nil {
		return e
	}
	mime, valid := Detect(data)
	reason := ""
	if int64(len(data)) > p.Config.MaxUpload {
		reason = "file_too_large"
	} else if !valid {
		reason = "unsupported_file_type"
	} else if p.Config.AV {
		if e = scan(ctx, p.Config.ClamAVAddr, data); e != nil {
			reason = "antivirus_rejected"
		}
	}
	if reason != "" {
		tx, e := p.Documents.Repo.Pool.Begin(ctx)
		if e != nil {
			return e
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if e = p.Documents.Repo.Fail(ctx, tx, a.ID, a.OwnerID, reason); e != nil {
			return e
		}
		if e = p.Documents.TransitionTx(ctx, tx, a.ID, a.OwnerID, documents.NeedsCorrection, staff.Actor{Role: staff.System}, reason); e != nil {
			return e
		}
		if e = tx.Commit(ctx); e != nil {
			return e
		}
		return p.Storage.Delete(ctx, "incoming/"+d.StorageKey)
	}
	encrypted, wrapped, e := crypto.Encrypt(p.Config.MasterKey, data)
	if e != nil {
		return e
	}
	if e = p.Storage.Write(ctx, "encrypted/"+d.StorageKey, encrypted); e != nil {
		return e
	}
	tx, e := p.Documents.Repo.Pool.Begin(ctx)
	if e != nil {
		return e
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if e = p.Documents.Repo.Finalize(ctx, tx, a.ID, a.OwnerID, mime, int64(len(data)), wrapped); e != nil {
		return e
	}
	if e = p.Documents.TransitionTx(ctx, tx, a.ID, a.OwnerID, documents.Uploaded, staff.Actor{Role: staff.System}, ""); e != nil {
		return e
	}
	if e = tx.Commit(ctx); e != nil {
		return e
	}
	return p.Storage.Delete(ctx, "incoming/"+d.StorageKey)
}
func scan(ctx context.Context, addr string, data []byte) error {
	conn, e := (&net.Dialer{Timeout: 10 * time.Second}).DialContext(ctx, "tcp", addr)
	if e != nil {
		return e
	}
	defer func() { _ = conn.Close() }()
	_ = conn.SetDeadline(time.Now().Add(45 * time.Second))
	if _, e = conn.Write([]byte("zINSTREAM\x00")); e != nil {
		return e
	}
	for offset := 0; offset < len(data); offset += 32768 {
		end := min(offset+32768, len(data))
		if e = binary.Write(conn, binary.BigEndian, uint32(end-offset)); e != nil {
			return e
		}
		if _, e = conn.Write(data[offset:end]); e != nil {
			return e
		}
	}
	if e = binary.Write(conn, binary.BigEndian, uint32(0)); e != nil {
		return e
	}
	resp, e := io.ReadAll(io.LimitReader(conn, 4096))
	if e != nil {
		return e
	}
	if !bytes.Contains(resp, []byte("stream: OK")) {
		return errors.New("clamav_rejected")
	}
	return nil
}

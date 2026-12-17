package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"os"
	"safar/internal/platform/config"
	"safar/internal/platform/crypto"
	"safar/internal/platform/storage"
)

func i18n(ru, en, ar string) []byte {
	b, _ := json.Marshal(map[string]string{"ru": ru, "en": en, "ar": ar})
	return b
}
func main() {
	if e := run(); e != nil {
		log.Fatal(e)
	}
}
func run() error {
	ctx := context.Background()
	c, e := config.Load()
	if e != nil {
		return e
	}
	pool, e := pgxpool.New(ctx, c.DatabaseURL)
	if e != nil {
		return e
	}
	defer pool.Close()
	store, e := storage.New(c)
	if e != nil {
		return e
	}
	if e = store.Init(ctx, c.WebOrigin); e != nil {
		return e
	}
	tx, e := pool.Begin(ctx)
	if e != nil {
		return e
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var seeded bool
	if e = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM accounts WHERE email='student@safar.demo')").Scan(&seeded); e != nil {
		return e
	}
	if seeded {
		fmt.Println("Demo seed already exists; no data changed.")
		return nil
	}
	hash := crypto.Password("Safar-Demo-2026!")
	ids := map[string]string{}
	for _, a := range []struct{ email, name, role string }{{"student", "Амир Каримов", "applicant"}, {"newstudent", "Новый абитуриент", "applicant"}, {"admin", "Администратор SAFAR", "admin"}, {"manager", "Менеджер SAFAR", "manager"}, {"docs", "Специалист SAFAR", "doc_specialist"}} {
		id := uuid.NewString()
		ids[a.email] = id
		totp := os.Getenv("SEED_STAFF_TOTP_SECRET")
		var secret any
		if totp != "" && a.role != "applicant" {
			secret = totp
		}
		if _, e = tx.Exec(ctx, "INSERT INTO accounts(id,email,name,role,password_hash,totp_secret) VALUES($1::uuid,$2,$3,$4,$5,$6)", id, a.email+"@safar.demo", a.name, a.role, hash, secret); e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, "INSERT INTO profiles(owner_id) VALUES($1::uuid)", id); e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, "INSERT INTO consents(owner_id,kind) VALUES($1::uuid,'personal_data')", id); e != nil {
			return e
		}
	}
	if _, e = tx.Exec(ctx, "INSERT INTO consents(owner_id,kind) VALUES($1::uuid,'ai')", ids["student"]); e != nil {
		return e
	}
	profile := map[string]string{"first_name": "Амир", "last_name": "Каримов", "birth_date": "2003-04-12", "citizenship": "Таджикистан", "phone": "", "education": "bachelor", "institution": "Демонстрационное учебное заведение", "graduation_year": "2025", "language": "en", "language_level": "B2", "country": "sa", "degree": "master", "field": "Информационные технологии"}
	b, _ := json.Marshal(profile)
	if _, e = tx.Exec(ctx, "UPDATE profiles SET data=$1,step=5,completed=true WHERE owner_id=$2::uuid", b, ids["student"]); e != nil {
		return e
	}
	programs := []string{}
	for i, country := range []struct{ code, ru, en, ar string }{{"sa", "Саудовская Аравия", "Saudi Arabia", "المملكة العربية السعودية"}, {"qa", "Катар", "Qatar", "قطر"}, {"ae", "ОАЭ", "United Arab Emirates", "الإمارات العربية المتحدة"}} {
		cid, uid, pid := uuid.NewString(), uuid.NewString(), uuid.NewString()
		if _, e = tx.Exec(ctx, "INSERT INTO countries(id,code,name,is_demo) VALUES($1::uuid,$2,$3,true)", cid, country.code, i18n(country.ru, country.en, country.ar)); e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, "INSERT INTO universities(id,country_id,name,is_demo) VALUES($1::uuid,$2::uuid,$3,true)", uid, cid, i18n("Демонстрационный университет "+country.ru, "Demo University · "+country.en, "جامعة تجريبية · "+country.ar)); e != nil {
			return e
		}
		titles := [][]string{{"Информационные технологии", "Information Technology", "تكنولوجيا المعلومات"}, {"Международный менеджмент", "International Management", "الإدارة الدولية"}, {"Архитектура и городская среда", "Architecture & Urban Studies", "العمارة والدراسات الحضرية"}}
		degree := "bachelor"
		if i == 0 {
			degree = "master"
		}
		if _, e = tx.Exec(ctx, "INSERT INTO programs(id,university_id,title,description,degree,language,is_demo) VALUES($1::uuid,$2::uuid,$3,$4,$5,'en',true)", pid, uid, i18n(titles[i][0], titles[i][1], titles[i][2]), i18n("Демонстрационная программа для знакомства с SAFAR. Это не предложение реального вуза. Требования, сроки и стоимость не установлены.", "A demonstration programme for exploring SAFAR. This is not an offer from a real institution. Requirements, dates and fees are not specified.", "برنامج تجريبي لاستكشاف سفار. هذا ليس عرضًا من مؤسسة حقيقية. المتطلبات والمواعيد والرسوم غير محددة."), degree); e != nil {
			return e
		}
		programs = append(programs, pid)
	}
	appIDs := []string{}
	for i, pid := range programs[:2] {
		id := uuid.NewString()
		status := "draft"
		if i == 0 {
			status = "review"
		}
		if _, e = tx.Exec(ctx, "INSERT INTO applications(id,owner_id,program_id,status) VALUES($1::uuid,$2::uuid,$3::uuid,$4)", id, ids["student"], pid, status); e != nil {
			return e
		}
		appIDs = append(appIDs, id)
		if _, e = tx.Exec(ctx, "INSERT INTO application_events(application_id,from_status,to_status,actor_role,comment) VALUES($1::uuid,'',$2,'system','Demo seed')", id, status); e != nil {
			return e
		}
	}
	for i, kind := range []string{"passport", "education", "transcript"} {
		id, key := uuid.NewString(), ids["student"]+"/"+uuid.NewString()
		content := []byte("%PDF-1.4\n1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj\n2 0 obj<</Type/Pages/Count 1/Kids[3 0 R]>>endobj\n3 0 obj<</Type/Page/Parent 2 0 R/MediaBox[0 0 300 200]/Contents 4 0 R/Resources<</Font<</F1 5 0 R>>>>>>endobj\n4 0 obj<</Length 60>>stream\nBT /F1 16 Tf 30 130 Td (SAFAR DEMO - SAMPLE DOCUMENT) Tj ET\nendstream endobj\n5 0 obj<</Type/Font/Subtype/Type1/BaseFont/Helvetica>>endobj\ntrailer<</Root 1 0 R>>\n%%EOF")
		encrypted, wrapped, e := crypto.Encrypt(c.MasterKey, content)
		if e != nil {
			return e
		}
		if e = store.Write(ctx, "encrypted/"+key, encrypted); e != nil {
			return e
		}
		status := []string{"approved", "translated", "needs_correction"}[i]
		if _, e = tx.Exec(ctx, "INSERT INTO documents(id,owner_id,application_id,name,kind,mime,size,status,upload_state,storage_key,wrapped_key) VALUES($1::uuid,$2::uuid,$3::uuid,$4,$5,'application/pdf',$6,$7,'complete',$8,$9)", id, ids["student"], appIDs[0], "demo-"+kind+".pdf", kind, len(content), status, key, wrapped); e != nil {
			return e
		}
		if _, e = tx.Exec(ctx, "INSERT INTO document_events(document_id,from_status,to_status,actor_role,comment) VALUES($1::uuid,'',$2,'system','Demo seed')", id, status); e != nil {
			return e
		}
	}
	if _, e = tx.Exec(ctx, "INSERT INTO favorites(owner_id,program_id) VALUES($1::uuid,$2::uuid)", ids["student"], programs[2]); e != nil {
		return e
	}
	for i, title := range [][]string{{"Самостоятельная подготовка", "Self-guided preparation", "تحضير ذاتي"}, {"Сопровождение заявки", "Application support", "دعم الطلب"}, {"Индивидуальное сопровождение", "Personalised support", "دعم مخصص"}} {
		if _, e = tx.Exec(ctx, "INSERT INTO plans(code,title,description) VALUES($1,$2,$3)", []string{"start", "support", "complete"}[i], i18n(title[0], title[1], title[2]), i18n("Состав услуг согласуется после заявки. Оплата не подключена.", "Service scope is confirmed after your request. Payments are not connected.", "يتم تأكيد نطاق الخدمات بعد الطلب. الدفع غير متصل.")); e != nil {
			return e
		}
	}
	if _, e = tx.Exec(ctx, "INSERT INTO application_documents(application_id,document_id) SELECT application_id,id FROM documents WHERE application_id IS NOT NULL ON CONFLICT DO NOTHING"); e != nil {
		return e
	}
	if e = seedNotification(ctx, tx, ids["student"]); e != nil {
		return e
	}
	if e = tx.Commit(ctx); e != nil {
		return e
	}
	fmt.Println("Demo data created. Accounts and local demo password are documented in README.md.")
	return nil
}
func seedNotification(ctx context.Context, tx pgx.Tx, owner string) error {
	_, e := tx.Exec(ctx, "INSERT INTO notifications(owner_id,kind,payload) VALUES($1::uuid,'document_status','{\"status\":\"needs_correction\"}'::jsonb)", owner)
	return e
}

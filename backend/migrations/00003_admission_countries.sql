-- +goose Up
-- Preserve country/program/application IDs while updating the demo destinations.
UPDATE universities u
SET name = replace(replace(replace(u.name::text,
    'Турция', 'Саудовская Аравия'),
    'Türkiye', 'Saudi Arabia'),
    'تركيا', 'المملكة العربية السعودية')::jsonb
FROM countries c
WHERE u.country_id = c.id AND c.code = 'tr' AND c.is_demo AND u.is_demo;

UPDATE universities u
SET name = replace(replace(replace(u.name::text,
    'Малайзия', 'Катар'),
    'Malaysia', 'Qatar'),
    'ماليزيا', 'قطر')::jsonb
FROM countries c
WHERE u.country_id = c.id AND c.code = 'my' AND c.is_demo AND u.is_demo;

UPDATE countries SET code = 'sa',
    name = '{"ru":"Саудовская Аравия","en":"Saudi Arabia","ar":"المملكة العربية السعودية"}'::jsonb
WHERE code = 'tr' AND is_demo;
UPDATE countries SET code = 'qa',
    name = '{"ru":"Катар","en":"Qatar","ar":"قطر"}'::jsonb
WHERE code = 'my' AND is_demo;

UPDATE profiles SET data = jsonb_set(data, '{country}', '"sa"'::jsonb), updated_at = now()
WHERE data->>'country' = 'tr';
UPDATE profiles SET data = jsonb_set(data, '{country}', '"qa"'::jsonb), updated_at = now()
WHERE data->>'country' = 'my';

-- +goose Down
UPDATE universities u
SET name = replace(replace(replace(u.name::text,
    'Саудовская Аравия', 'Турция'),
    'Saudi Arabia', 'Türkiye'),
    'المملكة العربية السعودية', 'تركيا')::jsonb
FROM countries c
WHERE u.country_id = c.id AND c.code = 'sa' AND c.is_demo AND u.is_demo;
UPDATE universities u
SET name = replace(replace(replace(u.name::text,
    'Катар', 'Малайзия'),
    'Qatar', 'Malaysia'),
    'قطر', 'ماليزيا')::jsonb
FROM countries c
WHERE u.country_id = c.id AND c.code = 'qa' AND c.is_demo AND u.is_demo;
UPDATE countries SET code = 'tr',
    name = '{"ru":"Турция","en":"Türkiye","ar":"تركيا"}'::jsonb
WHERE code = 'sa' AND is_demo;
UPDATE countries SET code = 'my',
    name = '{"ru":"Малайзия","en":"Malaysia","ar":"ماليزيا"}'::jsonb
WHERE code = 'qa' AND is_demo;
UPDATE profiles SET data = jsonb_set(data, '{country}', '"tr"'::jsonb), updated_at = now()
WHERE data->>'country' = 'sa';
UPDATE profiles SET data = jsonb_set(data, '{country}', '"my"'::jsonb), updated_at = now()
WHERE data->>'country' = 'qa';

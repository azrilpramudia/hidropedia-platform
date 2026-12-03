INSERT INTO roles (id, name, description)
VALUES
    ('00000000-0000-4000-8000-000000000001', 'admin', 'Administrator with full CMS access.'),
    ('00000000-0000-4000-8000-000000000002', 'editor', 'Content editor role reserved for future use.')
ON CONFLICT (name) DO NOTHING;

INSERT INTO categories (id, name, slug, description)
VALUES
    ('00000000-0000-4000-8000-000000000101', 'Hidroponik', 'hidroponik', 'Budidaya tanaman tanpa tanah.'),
    ('00000000-0000-4000-8000-000000000102', 'Akuaponik', 'akuaponik', 'Integrasi budidaya ikan dan tanaman.'),
    ('00000000-0000-4000-8000-000000000103', 'Pertanian Perkotaan', 'pertanian-perkotaan', 'Teknik pertanian untuk ruang perkotaan.'),
    ('00000000-0000-4000-8000-000000000104', 'Pertanian Cerdas', 'pertanian-cerdas', 'Teknologi dan otomasi untuk pertanian.')
ON CONFLICT (slug) DO NOTHING;

INSERT INTO tags (id, name, slug)
VALUES
    ('00000000-0000-4000-8000-000000000201', 'Pemula', 'pemula'),
    ('00000000-0000-4000-8000-000000000202', 'Nutrisi Tanaman', 'nutrisi-tanaman'),
    ('00000000-0000-4000-8000-000000000203', 'Panduan Praktis', 'panduan-praktis')
ON CONFLICT (slug) DO NOTHING;

# Panduan Brand — Krakit

Dokumen ini berisi identitas visual dan verbal **Krakit** sebagai acuan konsistensi di web, admin panel, media sosial, dan materi promosi.

## 1. Identitas Inti

- **Nama Brand:** `Krakit` (gabungan *Kreatif* + *Rakit*)
- **Tagline Utama:** *"Rakit Project IT Sambil Belajar."*
- **Tagline Singkat:** *"Build. Track. Understand."*
- **Deskripsi Singkat (Bio / Meta):**
  > Platform pengerjaan dan pembelajaran project IT berbasis *project-based learning* untuk mahasiswa. Pantau progress pengerjaan, pelajari video tutorial khusus projectmu, dan eksplorasi referensi belajar terkurasi.
- **Target Audiens:** Mahasiswa IT dan pemula yang butuh bantuan pengerjaan tugas/project sekaligus ingin memahami alur & teknologinya.

## 2. Makna & Penggunaan Logo

Simbol **Krakit** berbentuk huruf **K** yang tersusun dari tiga blok modular (batang vertikal + dua potongan diagonal), melambangkan proses *merakit* komponen kode menjadi aplikasi utuh yang terstruktur.

| File | Kegunaan |
|------|----------|
| `frontend/public/logo-mark.svg` | Ikon saja — untuk favicon, avatar sosmed, navbar sempit, atau watermark. |
| `frontend/public/logo.svg` | Logo lengkap (ikon + tulisan **Krakit**) — untuk header, README, deck, atau dokumen. |
| `frontend/app/icon.svg` | Favicon otomatis browser (Next.js App Router). |
| `frontend/public/og-image.jpg` | Gambar preview saat link dibagikan ke WhatsApp, Discord, LinkedIn, atau X/Twitter. |

**Aturan singkat:**
- Selalu beri ruang kosong (*clear space*) di sekitar logo minimal setara tinggi 1/4 ikon.
- Jangan memotong, memiringkan, atau mengubah rasio ikon.
- Gunakan latar belakang gelap (`#0F172A` atau tema dark) untuk kontras terbaik.

## 3. Palet Warna

Selaras dengan tema gelap DaisyUI (`data-theme="dark"`):

| Peran | Nama | Hex |
|-------|------|-----|
| Primary | Electric Indigo | `#6366F1` |
| Accent | Cyber Cyan | `#22D3EE` |
| Soft Accent | Indigo Light | `#818CF8` |
| Background Dark | Deep Slate | `#0F172A` |
| Text Primary | Slate 50 | `#F8FAFC` |
| Text Muted | Slate 400 | `#94A3B8` |

## 4. Tipografi

- **Heading & UI:** `Geist` (`--font-geist-sans`)
- **Kode & Label Teknis:** `Geist Mono` (`--font-geist-mono`)

## 5. Tone of Voice

- **Ramah, suportif, dan profesional** — posisikan Krakit sebagai *partner/mentor merakit project*, bukan sekadar jasa terima beres.
- Hindari kata **"joki"** pada copy publik agar brand lebih kredibel dan tahan lama.
- Contoh penulisan:
  - Gunakan: *"Rakit project IT sambil belajar"*, *"Order project"*, *"Pengerjaan & belajar"*.
  - Hindari: *"Order jokian"*, *"Jasa joki"*.

## 6. Checklist Kebutuhan Brand Berikutnya

- [ ] Amankan handle media sosial yang seragam (misal: `@krakit.dev` / `@krakit.id`).
- [ ] Cek ketersediaan domain (misal: `krakit.id`, `krakit.dev`, atau `krakit.my.id`).
- [ ] Ekspor `frontend/public/logo-mark.svg` ke PNG `512x512` jika diperlukan untuk foto profil WhatsApp Business / Instagram / GitHub Organization.
- [ ] Perbarui teks `NEXT_PUBLIC_WA` di `frontend/.env.local` dengan nomor WhatsApp Business resmi Krakit.
- [x] (Opsional) Ganti nama modul Go di `backend/go.mod` (`joki-backend` → `krakit-backend`) dan nama database (`joker` → `krakit`) bila sudah siap migrasi.

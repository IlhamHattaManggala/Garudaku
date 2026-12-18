package packagemgr

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type kompPageSpec struct {
	Slug       string
	Title      string
	Subtitle   string
	Badge      string
	StageHTML  string
	Code       string
	GuideTitle string
	GuideDesc  string
}

func daftarHalamanKomponen() []kompPageSpec {
	return []kompPageSpec{
		{
			Slug: "accordion", Title: "Accordion", Subtitle: "Panel lipat untuk tanya-jawab (FAQ) atau pengaturan lanjutan.", Badge: "ui/akordeon",
			StageHTML: `@komponen("ui/akordeon", { "judul": "Apa itu Garudaku & Nusantara?", "isi": "Garudaku adalah bahasa pemrograman mandiri Indonesia dengan framework web Nusantara." })
      @komponen("ui/akordeon", { "judul": "Bagaimana cara memakai komponen ini?", "isi": "Panggil @komponen(\"ui/akordeon\", { \"judul\": \"...\", \"isi\": \"...\" }) di file .nusa.gku mana saja." })`,
			Code: `&#64;komponen("ui/akordeon", { "judul": "Pertanyaan", "isi": "Jawaban..." })`,
			GuideTitle: "Kapan Memakai Accordion?", GuideDesc: "Gunakan untuk daftar pertanyaan atau detail panjang yang tidak perlu terbuka sekaligus agar halaman tetap ringkas.",
		},
		{
			Slug: "alert", Title: "Alert / Message", Subtitle: "Pesan status inline dengan varian lembut, judul opsional, serta ikon/aksi.", Badge: "ui/peringatan",
			StageHTML: `<div style="display:flex;flex-direction:column;gap:14px;">
        <div class="muted" style="font-size:12px;font-weight:700;">1. Peringatan dengan Judul &amp; Penjelasan</div>
        @komponen("ui/peringatan", { "varian": "alert-ok", "judul": "Sukses", "pesan": "Data berhasil disimpan ke basis data." })
        @komponen("ui/peringatan", { "varian": "alert-info", "judul": "Informasi", "pesan": "Pembaruan sistem tersedia untuk proyek Anda." })
        @komponen("ui/peringatan", { "varian": "alert-warn", "judul": "Peringatan", "pesan": "Pastikan kunci sesi produksi sudah diatur." })
        @komponen("ui/peringatan", { "varian": "alert-err", "judul": "Galat", "pesan": "Gagal terhubung ke layanan eksternal." })
        <div class="muted" style="font-size:12px;font-weight:700;margin-top:6px;">2. Peringatan Ringkas (Tanpa Judul)</div>
        @komponen("ui/peringatan", { "varian": "alert-info", "pesan": "Kata sandi Anda terakhir diubah 30 hari yang lalu." })
      </div>`,
			Code: `&#64;komponen("ui/peringatan", { "varian": "alert-ok", "judul": "Sukses", "pesan": "Data tersimpan." })`,
			GuideTitle: "Memilih Varian Alert", GuideDesc: "Gunakan alert-ok untuk konfirmasi berhasil, alert-info untuk pengumuman, alert-warn untuk kehati-hatian, dan alert-err untuk kesalahan.",
		},
		{
			Slug: "avatar", Title: "Avatar & Group", Subtitle: "Inisial pengguna berbagai ukuran, indikator status online, dan grup bertumpuk.", Badge: "ui/avatar",
			StageHTML: `<div style="display:flex;flex-direction:column;gap:16px;">
        <div>
          <div class="muted" style="font-size:12px;font-weight:700;margin-bottom:8px;">1. Ukuran (Kecil, Sedang, Besar) &amp; Status Online</div>
          <div style="display:flex;gap:16px;align-items:center;flex-wrap:wrap;">
            @komponen("ui/avatar", { "inisial": "GR", "ukuran": "avatar-sm", "status": "1" })
            @komponen("ui/avatar", { "inisial": "NS", "ukuran": "avatar-md", "status": "1" })
            @komponen("ui/avatar", { "inisial": "ID", "ukuran": "avatar-lg", "status": "1" })
            @komponen("ui/avatar", { "inisial": "OF", "ukuran": "avatar-lg", "status": "" })
          </div>
        </div>
        <div>
          <div class="muted" style="font-size:12px;font-weight:700;margin-bottom:8px;">2. Grup Avatar Bertumpuk (Avatar Group)</div>
          <div class="avatar-group">
            <span class="avatar avatar-md">AD</span>
            <span class="avatar avatar-md">SR</span>
            <span class="avatar avatar-md">BW</span>
            <span class="avatar avatar-md">+5</span>
          </div>
        </div>
      </div>`,
			Code: `&#64;komponen("ui/avatar", { "inisial": "GR", "ukuran": "avatar-md", "status": "1" })`,
			GuideTitle: "Ukuran & Status Avatar", GuideDesc: "Tersedia ukuran avatar-sm, avatar-md, dan avatar-lg. Isi properti status dengan \"1\" untuk menampilkan titik hijau online.",
		},
		{
			Slug: "badge", Title: "Badge & Tag", Subtitle: "Label status kapsul, lencana bertitik indikator, dan lencana tautan.", Badge: "ui/lencana",
			StageHTML: `<div style="display:flex;flex-direction:column;gap:16px;">
        <div>
          <div class="muted" style="font-size:12px;font-weight:700;margin-bottom:8px;">1. Varian Warna Status</div>
          <div style="display:flex;gap:10px;flex-wrap:wrap;align-items:center;">
            @komponen("ui/lencana", { "teks": "Emas / Utama", "varian": "badge-gold" })
            @komponen("ui/lencana", { "teks": "Aktif / Sukses", "varian": "badge-ok" })
            @komponen("ui/lencana", { "teks": "Informasi", "varian": "badge-info" })
            @komponen("ui/lencana", { "teks": "Peringatan", "varian": "badge-warn" })
            @komponen("ui/lencana", { "teks": "Galat", "varian": "badge-err" })
            @komponen("ui/lencana", { "teks": "Netral", "varian": "badge-neutral" })
          </div>
        </div>
        <div>
          <div class="muted" style="font-size:12px;font-weight:700;margin-bottom:8px;">2. Lencana dengan Titik Indikator</div>
          <div style="display:flex;gap:10px;flex-wrap:wrap;align-items:center;">
            @komponen("ui/lencana", { "teks": "&#9679; Online", "varian": "badge-ok" })
            @komponen("ui/lencana", { "teks": "&#9679; Menunggu", "varian": "badge-warn" })
            @komponen("ui/lencana", { "teks": "&#9679; Terputus", "varian": "badge-err" })
          </div>
        </div>
      </div>`,
			Code: `&#64;komponen("ui/lencana", { "teks": "Aktif", "varian": "badge-ok" })`,
			GuideTitle: "Fungsi Badge", GuideDesc: "Dipakai untuk menandai status baris tabel, versi rilis, atau kategori singkat tanpa mengganggu tata letak.",
		},
		{
			Slug: "breadcrumb", Title: "Breadcrumb", Subtitle: "Penunjuk jalur navigasi hierarkis seperti Home > Menu > Submenu.", Badge: "ui/roti_remah",
			StageHTML: `<div style="display:flex;flex-direction:column;gap:12px;">
        @komponen("ui/roti_remah", { "item": "<a href='/dasbor'>Home</a><span>&rsaquo;</span><a href='#menu'>Menu</a><span>&rsaquo;</span><a href='#sub'>Komponen</a><span>&rsaquo;</span><strong>Breadcrumb</strong>" })
        @komponen("ui/roti_remah", { "item": "<a href='/dasbor'>Beranda</a><span>/</span><a href='/pengguna'>Pengguna</a><span>/</span><strong>Detail Akun</strong>" })
      </div>`,
			Code: `&#64;komponen("ui/roti_remah", { "item": "&lt;a href='/dasbor'&gt;Home&lt;/a&gt;&lt;span&gt;&amp;rsaquo;&lt;/span&gt;&lt;a href='#'&gt;Menu&lt;/a&gt;&lt;span&gt;&amp;rsaquo;&lt;/span&gt;&lt;strong&gt;Halaman&lt;/strong&gt;" })`,
			GuideTitle: "Navigasi Jalur (Home > Menu > ...)", GuideDesc: "Membantu pengguna mengetahui posisi mereka di dalam aplikasi dan kembali ke level induk dengan satu klik.",
		},
		{
			Slug: "carousel", Title: "Carousel", Subtitle: "Slider gambar dan konten dengan dukungan putar otomatis (delay), titik indikator, dan jeda saat hover.", Badge: "ui/karusel",
			StageHTML: `@komponen("ui/karusel", { "id": "demo-karusel", "delay": "3500", "slide": "<div class='carousel-slide aktif'><img src='/publik/gambar/garudaku.svg' alt='Garudaku' class='carousel-img'><div class='carousel-caption'><strong>Slide 1 &middot; Gambar &amp; Logo Garudaku</strong><p class='muted'>Mendukung tag &lt;img class='carousel-img'&gt; dengan putar otomatis setiap 3,5 detik.</p></div></div><div class='carousel-slide'><div class='carousel-caption' style='padding:32px 24px;'><strong>Slide 2 &middot; 71 Komponen UI Siap Pakai</strong><p class='muted'>Arahkan kursor ke carousel untuk menjeda putar otomatis sementara.</p></div></div><div class='carousel-slide'><div class='carousel-caption' style='padding:32px 24px;'><strong>Slide 3 &middot; Mode Terang &amp; Gelap</strong><p class='muted'>Navigasi via tombol panah atau klik titik indikator di bawah.</p></div></div>" })`,
			Code: `&#64;komponen("ui/karusel", { "id": "karusel-1", "delay": "3500", "slide": "&lt;div class='carousel-slide aktif'&gt;&lt;img src='...' class='carousel-img'&gt;...&lt;/div&gt;" })`,
			GuideTitle: "Gambar & Putar Otomatis (Delay)", GuideDesc: "Tambahkan tag <img> dengan kelas carousel-img di dalam slide, lalu isi properti delay dalam milidetik (misalnya 3500 untuk 3,5 detik; kosongkan jika ingin manual).",
		},
		{
			Slug: "button", Title: "Button", Subtitle: "Tombol aksi dengan 7 tingkat severity, ukuran sm/normal/lg, kapsul membulat, ikon fleksibel, serta status loading & nonaktif.", Badge: "ui/tombol",
			StageHTML: `<div style="display:flex;flex-direction:column;gap:20px;">
        <div>
          <div class="muted" style="font-size:12px;font-weight:700;margin-bottom:8px;">1. Varian Warna Kontekstual (Severities)</div>
          <div style="display:flex;gap:10px;flex-wrap:wrap;align-items:center;">
            @komponen("ui/tombol", { "teks": "Primary", "varian": "btn-gold", "tipe": "button" })
            @komponen("ui/tombol", { "teks": "Secondary", "varian": "btn-secondary", "tipe": "button" })
            @komponen("ui/tombol", { "teks": "Success", "varian": "btn-success", "tipe": "button" })
            @komponen("ui/tombol", { "teks": "Info", "varian": "btn-info", "tipe": "button" })
            @komponen("ui/tombol", { "teks": "Warning", "varian": "btn-warn", "tipe": "button" })
            @komponen("ui/tombol", { "teks": "Danger", "varian": "btn-danger", "tipe": "button" })
            @komponen("ui/tombol", { "teks": "Contrast", "varian": "btn-contrast", "tipe": "button" })
            @komponen("ui/tombol", { "teks": "Outlined", "varian": "btn-outline", "tipe": "button" })
            @komponen("ui/tombol", { "teks": "Ghost", "varian": "btn-ghost", "tipe": "button" })
          </div>
        </div>
        <div>
          <div class="muted" style="font-size:12px;font-weight:700;margin-bottom:8px;">2. Varian Ukuran (Kecil, Normal, Besar)</div>
          <div style="display:flex;gap:10px;flex-wrap:wrap;align-items:center;">
            @komponen("ui/tombol", { "teks": "Ukuran Kecil", "varian": "btn-gold btn-sm", "tipe": "button" })
            @komponen("ui/tombol", { "teks": "Ukuran Normal", "varian": "btn-gold", "tipe": "button" })
            @komponen("ui/tombol", { "teks": "Ukuran Besar", "varian": "btn-gold btn-lg", "tipe": "button" })
          </div>
        </div>
        <div>
          <div class="muted" style="font-size:12px;font-weight:700;margin-bottom:8px;">3. Kapsul Membulat, Ikon Kiri/Kanan &amp; Loading/Nonaktif</div>
          <div style="display:flex;gap:10px;flex-wrap:wrap;align-items:center;">
            @komponen("ui/tombol", { "teks": "Kapsul Utama", "varian": "btn-gold btn-pill", "tipe": "button" })
            @komponen("ui/tombol", { "teks": "Unduh Berkas", "varian": "btn-outline btn-pill", "tipe": "button" })
            <button type="button" class="btn-gold"><svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2"><path d="M5 12h14"/><path d="M12 5v14"/></svg><span>Ikon Kiri</span></button>
            <button type="button" class="btn-outline"><span>Ikon Kanan</span><svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2"><path d="M5 12h14"/><path d="m12 5 7 7-7 7"/></svg></button>
            <button type="button" class="btn-gold"><span class="btn-spinner"></span><span>Menyimpan...</span></button>
            <button type="button" class="btn-outline" disabled>Nonaktif</button>
          </div>
        </div>
        <div>
          <div class="muted" style="font-size:12px;font-weight:700;margin-bottom:8px;">4. Tombol Lebar Penuh (Block Button)</div>
          @komponen("ui/tombol", { "teks": "Lanjutkan ke Pembayaran", "varian": "btn-gold full-w", "tipe": "button" })
        </div>
      </div>`,
			Code: `&#64;komponen("ui/tombol", { "teks": "Simpan", "varian": "btn-gold btn-pill", "tipe": "button" })`,
			GuideTitle: "Varian, Ukuran & Status Tombol", GuideDesc: "Gabungkan kelas varian (btn-gold, btn-success, btn-danger, btn-outline, btn-ghost) dengan ukuran (btn-sm, btn-lg) atau kapsul (btn-pill).",
		},
		{
			Slug: "button-group", Title: "Button Group", Subtitle: "Pengelompokan beberapa tombol aksi yang saling berkaitan.", Badge: "ui/grup_tombol",
			StageHTML: `@komponen("ui/grup_tombol", { "isi": "<button type='button' class='btn-gold btn-sm'>Harian</button><button type='button' class='btn-ghost btn-sm'>Mingguan</button><button type='button' class='btn-ghost btn-sm'>Bulanan</button>" })`,
			Code: `&#64;komponen("ui/grup_tombol", { "isi": "&lt;button class='btn-gold btn-sm'&gt;Harian&lt;/button&gt;..." })`,
			GuideTitle: "Aksi Berdekatan", GuideDesc: "Ideal untuk filter rentang waktu atau grup aksi cepat (Simpan, Duplikat, Hapus) dalam satu kapsul rapi.",
		},
		{
			Slug: "card", Title: "Card", Subtitle: "Wadah konten serbaguna dengan judul, subjudul, isi, dan footer.", Badge: "ui/kartu",
			StageHTML: `@komponen("ui/kartu", { "judul": "Ringkasan Proyek", "subjudul": "Kartu standar dengan area isi dan footer.", "isi": "<p class='muted'>Gunakan kartu untuk mengelompokkan informasi yang saling berkaitan secara visual.</p>", "footer": "<span class='badge-gold'>Footer Kartu</span>" })`,
			Code: `&#64;komponen("ui/kartu", { "judul": "Judul", "subjudul": "Subjudul", "isi": "...", "footer": "..." })`,
			GuideTitle: "Struktur Kartu", GuideDesc: "Hanya properti isi yang wajib; judul, subjudul, dan footer bersifat opsional.",
		},
		{
			Slug: "callout", Title: "Callout / Info Box", Subtitle: "Kotak sorotan untuk tips, pengumuman, atau catatan penting.", Badge: "ui/kotak_info",
			StageHTML: `@komponen("ui/kotak_info", { "label": "Tips", "judul": "Optimalkan Performa", "pesan": "Gunakan perintah garudaku build untuk menghasilkan binary native yang sangat cepat." })`,
			Code: `&#64;komponen("ui/kotak_info", { "label": "Tips", "judul": "Catatan", "pesan": "..." })`,
			GuideTitle: "Menyorot Informasi", GuideDesc: "Lebih menonjol daripada teks biasa, cocok untuk panduan singkat di dalam dokumentasi atau formulir.",
		},
		{
			Slug: "chart-bar", Title: "Chart: Bar", Subtitle: "Grafik batang responsif untuk perbandingan data bulanan.", Badge: "ui/bagan_batang",
			StageHTML: `@komponen("ui/bagan_batang", { "judul": "Pendapatan Bulanan (Juta Rp)", "batang": "<div class='chart-col'><span class='muted' style='font-size:11px;'>48jt</span><div class='chart-bar' style='height:48%'></div><span class='muted'>Jan</span></div><div class='chart-col'><span class='muted' style='font-size:11px;'>64jt</span><div class='chart-bar' style='height:64%'></div><span class='muted'>Feb</span></div><div class='chart-col'><span class='muted' style='font-size:11px;'>82jt</span><div class='chart-bar' style='height:82%'></div><span class='muted'>Mar</span></div><div class='chart-col'><span class='muted' style='font-size:11px;'>95jt</span><div class='chart-bar' style='height:95%'></div><span class='muted'>Apr</span></div>" })`,
			Code: `&#64;komponen("ui/bagan_batang", { "judul": "Pendapatan", "batang": "..." })`,
			GuideTitle: "Grafik Batang CSS", GuideDesc: "Ringan tanpa pustaka eksternal dan otomatis menyesuaikan warna saat mode Terang/Gelap diubah.",
		},
		{
			Slug: "chart-donut", Title: "Chart: Donut", Subtitle: "Grafik cincin untuk menampilkan proporsi dan persentase.", Badge: "ui/bagan_donat",
			StageHTML: `@komponen("ui/bagan_donat", { "judul": "Distribusi Paket Pengguna", "total": "100%", "legenda": "<div style='font-size:13px;display:flex;align-items:center;gap:8px;'><span style='width:10px;height:10px;border-radius:50%;background:var(--gold);'></span><strong>48%</strong> Paket Pro</div><div style='font-size:13px;display:flex;align-items:center;gap:8px;'><span style='width:10px;height:10px;border-radius:50%;background:var(--success);'></span><strong>30%</strong> Paket Bisnis</div><div style='font-size:13px;display:flex;align-items:center;gap:8px;' class='muted'><span style='width:10px;height:10px;border-radius:50%;background:var(--border);'></span><strong>22%</strong> Gratis</div>" })`,
			Code: `&#64;komponen("ui/bagan_donat", { "judul": "Distribusi", "total": "100%", "legenda": "..." })`,
			GuideTitle: "Proporsi Data", GuideDesc: "Cocok untuk memperlihatkan pembagian kategori seperti paket langganan atau sumber trafik.",
		},
		{
			Slug: "chart-line", Title: "Chart: Line", Subtitle: "Grafik garis tren SVG dengan area gradien halus.", Badge: "ui/bagan_garis",
			StageHTML: `@komponen("ui/bagan_garis", { "judul": "Tren Kunjungan Mingguan" })`,
			Code: `&#64;komponen("ui/bagan_garis", { "judul": "Tren Kunjungan" })`,
			GuideTitle: "Grafik Garis Tren", GuideDesc: "Menampilkan pergerakan naik-turun dari waktu ke waktu secara tajam di semua resolusi layar.",
		},
		{
			Slug: "checkbox", Title: "Checkbox", Subtitle: "Kotak centang dengan judul dan deskripsi opsional.", Badge: "ui/kotak_centang",
			StageHTML: `@komponen("ui/kotak_centang", { "id": "cb-1", "nama": "setuju", "label": "Saya menyetujui syarat dan ketentuan", "deskripsi": "Centang opsi ini sebelum melanjutkan pendaftaran." })`,
			Code: `&#64;komponen("ui/kotak_centang", { "id": "setuju", "nama": "setuju", "label": "Setuju", "deskripsi": "..." })`,
			GuideTitle: "Pilihan Biner Formulir", GuideDesc: "Gunakan untuk persetujuan atau memilih lebih dari satu opsi dalam formulir.",
		},
		{
			Slug: "chip", Title: "Chip", Subtitle: "Label kapsul ringkas untuk tag, topik, atau filter aktif.", Badge: "ui/cip",
			StageHTML: `<div style="display:flex;gap:8px;flex-wrap:wrap;">
        @komponen("ui/cip", { "teks": "Garudaku v1.0" })
        @komponen("ui/cip", { "teks": "Nusa UI" })
        @komponen("ui/cip", { "teks": "SQLite" })
        @komponen("ui/cip", { "teks": "Multi-Bahasa" })
      </div>`,
			Code: `&#64;komponen("ui/cip", { "teks": "Nusa UI" })`,
			GuideTitle: "Tag & Filter", GuideDesc: "Menampilkan kata kunci atau kategori yang melekat pada sebuah entitas.",
		},
		{
			Slug: "color-picker", Title: "Color Picker", Subtitle: "Pemilih warna interaktif dengan pratinjau kode heksadesimal.", Badge: "ui/warna",
			StageHTML: `@komponen("ui/warna", { "id": "cp-1", "nama": "aksen", "label": "Warna Aksen Merek", "nilai": "#d97706" })`,
			Code: `&#64;komponen("ui/warna", { "id": "warna", "nama": "warna", "label": "Warna Aksen", "nilai": "#d97706" })`,
			GuideTitle: "Kustomisasi Tema", GuideDesc: "Memudahkan pengguna memilih warna aksen pada halaman pengaturan tampilan.",
		},
		{
			Slug: "confirm-dialog", Title: "Confirm Dialog", Subtitle: "Dialog konfirmasi khusus untuk tindakan berisiko seperti hapus data.", Badge: "ui/konfirmasi",
			StageHTML: `<button type="button" class="btn-danger" onclick="document.getElementById('demo-konf').hidden=false">Hapus Data</button>
      @komponen("ui/konfirmasi", { "id": "demo-konf", "judul": "Hapus Data Terpilih?", "pesan": "Data yang sudah dihapus tidak dapat dikembalikan lagi.", "batal": "Batal", "setuju": "Ya, Hapus" })`,
			Code: `&#64;komponen("ui/konfirmasi", { "id": "hapus", "judul": "Hapus?", "pesan": "...", "batal": "Batal", "setuju": "Hapus" })`,
			GuideTitle: "Mencegah Salah Klik", GuideDesc: "Selalu pasang dialog konfirmasi sebelum mengeksekusi aksi permanen.",
		},
		{
			Slug: "context-menu", Title: "Context Menu", Subtitle: "Daftar aksi cepat lengkap dengan petunjuk pintasan keyboard.", Badge: "ui/menu_konteks",
			StageHTML: `@komponen("ui/menu_konteks", { "item": "<a href='#a1' class='menu-item-row'><span>Lihat Detail</span><span class='muted'>Enter</span></a><a href='#a2' class='menu-item-row'><span>Duplikat</span><span class='muted'>Ctrl+D</span></a><a href='#a3' class='menu-item-row' style='color:var(--danger)'><span>Hapus</span><span class='muted'>Del</span></a>" })`,
			Code: `&#64;komponen("ui/menu_konteks", { "item": "..." })`,
			GuideTitle: "Menu Aksi Ringkas", GuideDesc: "Ideal untuk menu dropdown baris tabel atau panel aksi cepat.",
		},
		{
			Slug: "data-table", Title: "Data Table", Subtitle: "Tabel data responsif dengan avatar pengguna, lencana status, tombol aksi ikon, dan footer ringkasan.", Badge: "ui/tabel",
			StageHTML: `@komponen("ui/tabel", { "id_tbody": "tbl-demo", "kolom": "<th>Pengguna</th><th>Peran</th><th>Status</th><th>Aksi</th>", "baris": "<tr><td style='display:flex;align-items:center;gap:10px;'><span class='avatar avatar-sm'>AG</span><div><strong>Admin Garudaku</strong><div class='muted' style='font-size:12px;'>admin@garudaku.id</div></div></td><td>Administrator</td><td><span class='badge-ok'>Aktif</span></td><td><button type='button' class='btn-outline btn-sm btn-icon' title='Edit'>&#9998;</button></td></tr><tr><td style='display:flex;align-items:center;gap:10px;'><span class='avatar avatar-sm'>SR</span><div><strong>Siti Rahma</strong><div class='muted' style='font-size:12px;'>siti@garudaku.id</div></div></td><td>Editor</td><td><span class='badge-info'>Verifikasi</span></td><td><button type='button' class='btn-outline btn-sm btn-icon' title='Edit'>&#9998;</button></td></tr><tr><td style='display:flex;align-items:center;gap:10px;'><span class='avatar avatar-sm'>AW</span><div><strong>Andi Wijaya</strong><div class='muted' style='font-size:12px;'>andi@garudaku.id</div></div></td><td>Pengguna</td><td><span class='badge-warn'>Menunggu</span></td><td><button type='button' class='btn-outline btn-sm btn-icon' title='Edit'>&#9998;</button></td></tr>", "footer_kiri": "Menampilkan 3 dari 12 entri", "footer_kanan": "ui/tabel" })`,
			Code: `&#64;komponen("ui/tabel", { "id_tbody": "tbl", "kolom": "&lt;th&gt;Nama&lt;/th&gt;", "baris": "..." })`,
			GuideTitle: "Menampilkan Data Terstruktur", GuideDesc: "Mendukung horizontal scroll otomatis di layar kecil agar tata letak tidak pecah.",
		},
		{
			Slug: "date-picker", Title: "Date Picker", Subtitle: "Pemilih tanggal kalender native browser yang ringan.", Badge: "ui/tanggal",
			StageHTML: `@komponen("ui/tanggal", { "id": "dp-1", "nama": "tanggal", "label": "Tanggal Mulai", "nilai": "2026-12-17" })`,
			Code: `&#64;komponen("ui/tanggal", { "id": "tgl", "nama": "tgl", "label": "Tanggal", "nilai": "2026-12-17" })`,
			GuideTitle: "Input Tanggal", GuideDesc: "Memastikan format tanggal selalu valid (YYYY-MM-DD) sebelum dikirim ke peladen.",
		},
		{
			Slug: "divider", Title: "Divider", Subtitle: "Garis pemisah horizontal dengan label opsional di bagian tengah.", Badge: "ui/pemisah",
			StageHTML: `<div class="card">
        <p class="muted">Bagian Pertama</p>
        @komponen("ui/pemisah", { "teks": "Atau lanjutkan dengan" })
        <p class="muted">Bagian Kedua</p>
      </div>`,
			Code: `&#64;komponen("ui/pemisah", { "teks": "Atau" })`,
			GuideTitle: "Pemisah Visual", GuideDesc: "Memisahkan dua blok konten dalam satu kartu atau formulir.",
		},
		{
			Slug: "drawer", Title: "Drawer", Subtitle: "Panel geser dari sisi kanan layar untuk detail atau filter lanjutan.", Badge: "ui/laci",
			StageHTML: `<button type="button" class="btn-outline" onclick="document.getElementById('demo-laci').hidden=false">Buka Drawer Kanan</button>
      @komponen("ui/laci", { "id": "demo-laci", "judul": "Filter Lanjutan", "isi": "Gunakan panel samping ini untuk filter tabel atau detail transaksi tanpa berpindah halaman.", "tutup": "Tutup" })`,
			Code: `&#64;komponen("ui/laci", { "id": "laci-1", "judul": "Detail", "isi": "...", "tutup": "Tutup" })`,
			GuideTitle: "Panel Samping", GuideDesc: "Lebih lega daripada modal saat menampilkan formulir filter atau rincian data panjang.",
		},
		{
			Slug: "dropdown", Title: "Dropdown Menu", Subtitle: "Tombol pemicu menu melayang interaktif untuk opsi tindakan.", Badge: "ui/menu_tarik",
			StageHTML: `@komponen("ui/menu_tarik", { "teks": "Opsi Tindakan", "varian": "btn-outline", "item": "<a href='#d1' class='dropdown-item'>Lihat Detail</a><a href='#d2' class='dropdown-item'>Duplikat Data</a><a href='#d3' class='dropdown-item' style='color:var(--danger)'>Hapus Permanen</a>" })`,
			Code: `&#64;komponen("ui/menu_tarik", { "teks": "Opsi", "varian": "btn-outline", "item": "&lt;a href='#' class='dropdown-item'&gt;Detail&lt;/a&gt;" })`,
			GuideTitle: "Menu Tarik Interaktif", GuideDesc: "Klik tombol untuk membuka/menutup daftar menu, dan klik area luar untuk menutupnya otomatis.",
		},
		{
			Slug: "empty-state", Title: "Empty State", Subtitle: "Tampilan informatif saat daftar atau pencarian belum memiliki data.", Badge: "ui/kosong",
			StageHTML: `@komponen("ui/kosong", { "judul": "Belum Ada Data", "deskripsi": "Belum ada catatan yang ditambahkan. Klik tombol di bawah untuk memulai.", "aksi_teks": "Muat Ulang", "aksi_href": "/dasbor/komponen/empty-state" })`,
			Code: `&#64;komponen("ui/kosong", { "judul": "Belum Ada Data", "deskripsi": "...", "aksi_teks": "Tambah", "aksi_href": "#" })`,
			GuideTitle: "Menghindari Layar Kosong", GuideDesc: "Memberi tahu pengguna mengapa daftar kosong sekaligus menyediakan tombol aksi berikutnya.",
		},
		{
			Slug: "fieldset", Title: "Fieldset", Subtitle: "Bingkai pengelompokan kolom formulir dengan judul legenda.", Badge: "ui/fieldset",
			StageHTML: `@komponen("ui/fieldset", { "judul": "Informasi Kontak", "isi": "<div class='form-grid'><input class='input' placeholder='Nomor Telepon'><input class='input' placeholder='Kota'></div>" })`,
			Code: `&#64;komponen("ui/fieldset", { "judul": "Informasi Kontak", "isi": "..." })`,
			GuideTitle: "Mengelompokkan Input", GuideDesc: "Membantu memisahkan bagian formulir yang panjang agar lebih mudah dipindai.",
		},
		{
			Slug: "file-upload", Title: "File Upload", Subtitle: "Area Dropzone yang langsung menampilkan nama berkas terpilih.", Badge: "ui/unggah_berkas",
			StageHTML: `@komponen("ui/unggah_berkas", { "id": "fu-1", "nama": "berkas", "tombol": "Pilih Berkas", "judul": "Tarik &amp; lepas berkas ke sini", "petunjuk": "Mendukung PNG, JPG, PDF maksimal 10 MB." })`,
			Code: `&#64;komponen("ui/unggah_berkas", { "id": "upload", "nama": "berkas", "tombol": "Pilih Berkas", "judul": "...", "petunjuk": "..." })`,
			GuideTitle: "Unggah Berkas", GuideDesc: "Menampilkan batas format dan ukuran berkas sebelum pengguna memilih dokumen.",
		},
		{
			Slug: "gallery", Title: "Gallery / Media", Subtitle: "Susunan grid kartu gambar dan pratinjau media.", Badge: "ui/galeri",
			StageHTML: `@komponen("ui/galeri", { "item": "<div class='card' style='padding:0;overflow:hidden;'><div style='height:100px;background:linear-gradient(135deg,var(--gold-soft),var(--surface-2));display:flex;align-items:center;justify-content:center;font-weight:700;color:var(--gold);'>Banner</div><div style='padding:14px;'><strong>Sampul Utama</strong><p class='muted'>Rasio 16:9.</p></div></div><div class='card' style='padding:0;overflow:hidden;'><div style='height:100px;background:linear-gradient(135deg,var(--surface-2),var(--border));display:flex;align-items:center;justify-content:center;font-weight:700;'>Foto</div><div style='padding:14px;'><strong>Katalog Produk</strong><p class='muted'>Resolusi tinggi.</p></div></div>" })`,
			Code: `&#64;komponen("ui/galeri", { "item": "..." })`,
			GuideTitle: "Galeri Visual", GuideDesc: "Menampilkan koleksi foto produk, portofolio, atau lampiran media secara responsif.",
		},
		{
			Slug: "icon-button", Title: "Icon Button", Subtitle: "Tombol khusus ikon tanpa teks untuk toolbar, tabel, dan aksi cepat.", Badge: "ui/tombol_ikon",
			StageHTML: `<div style="display:flex;gap:10px;flex-wrap:wrap;align-items:center;">
        @komponen("ui/tombol_ikon", { "tipe": "button", "varian": "btn-gold", "judul": "Cari", "ikon": "<svg width='16' height='16' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2'><circle cx='11' cy='11' r='8'/><path d='m21 21-4.3-4.3'/></svg>" })
        @komponen("ui/tombol_ikon", { "tipe": "button", "varian": "btn-outline", "judul": "Edit", "ikon": "<svg width='16' height='16' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2'><path d='M12 20h9'/><path d='M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4Z'/></svg>" })
        @komponen("ui/tombol_ikon", { "tipe": "button", "varian": "btn-ghost", "judul": "Pengaturan", "ikon": "<svg width='16' height='16' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2'><circle cx='12' cy='12' r='3'/><path d='M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9c.26.604.852.997 1.51 1H21a2 2 0 0 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z'/></svg>" })
        @komponen("ui/tombol_ikon", { "tipe": "button", "varian": "btn-success btn-pill", "judul": "Setuju", "ikon": "<svg width='16' height='16' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2.4'><polyline points='20 6 9 17 4 12'/></svg>" })
        @komponen("ui/tombol_ikon", { "tipe": "button", "varian": "btn-danger btn-pill", "judul": "Hapus", "ikon": "<svg width='16' height='16' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2'><polyline points='3 6 5 6 21 6'/><path d='M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2'/></svg>" })
        @komponen("ui/tombol_ikon", { "tipe": "button", "varian": "btn-outline btn-pill", "judul": "Unduh", "ikon": "<svg width='16' height='16' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='2'><path d='M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4'/><polyline points='7 10 12 15 17 10'/><line x1='12' y1='15' x2='12' y2='3'/></svg>" })
      </div>`,
			Code: `&#64;komponen("ui/tombol_ikon", { "tipe": "button", "varian": "btn-outline btn-pill", "judul": "Edit", "ikon": "&lt;svg...&gt;" })`,
			GuideTitle: "Tombol Hanya Ikon", GuideDesc: "Selalu isi properti judul agar aksesibel untuk pembaca layar dan menampilkan tooltip bawaan browser.",
		},
		{
			Slug: "input-group", Title: "Input Group", Subtitle: "Kolom masukan dengan teks awalan dan akhiran (seperti Rp atau .com).", Badge: "ui/grup_input",
			StageHTML: `@komponen("ui/grup_input", { "id": "ig-1", "nama": "harga", "tipe": "number", "label": "Harga Produk", "awalan": "Rp", "akhiran": ".00", "placeholder": "150000" })`,
			Code: `&#64;komponen("ui/grup_input", { "id": "harga", "nama": "harga", "tipe": "number", "label": "Harga", "awalan": "Rp", "akhiran": ".00", "placeholder": "150000" })`,
			GuideTitle: "Awalan & Akhiran", GuideDesc: "Memperjelas satuan nilai sehingga pengguna tidak perlu mengetik simbol mata uang atau domain.",
		},
		{
			Slug: "input-otp", Title: "Input OTP", Subtitle: "6 kotak verifikasi PIN/OTP yang otomatis berpindah fokus saat diketik.", Badge: "ui/otp",
			StageHTML: `@komponen("ui/otp", { "label": "Masukkan Kode Verifikasi 6 Digit" })`,
			Code: `&#64;komponen("ui/otp", { "label": "Kode Verifikasi" })`,
			GuideTitle: "Verifikasi PIN / OTP", GuideDesc: "Ketik satu digit maka fokus otomatis pindah ke kotak berikutnya; tekan Backspace untuk mundur.",
		},
		{
			Slug: "input-text", Title: "Input Text", Subtitle: "Kolom masukan standar untuk teks, email, angka, beserta pesan petunjuk dan pesan galat.", Badge: "ui/input",
			StageHTML: `<div class="form-grid">
        @komponen("ui/input", { "id": "it-1", "nama": "nama", "tipe": "text", "label": "Input Standar", "placeholder": "Masukkan nama lengkap...", "petunjuk": "Nama akan tampil di profil." })
        @komponen("ui/input", { "id": "it-2", "nama": "email", "tipe": "email", "label": "Input Email (Dengan Galat)", "placeholder": "nama@contoh.id", "galat": "Format alamat email belum valid." })
      </div>`,
			Code: `&#64;komponen("ui/input", { "id": "nama", "nama": "nama", "tipe": "text", "label": "Nama", "placeholder": "...", "petunjuk": "...", "galat": "" })`,
			GuideTitle: "Input Standar & Validasi", GuideDesc: "Dilengkapi label, fokus ring emas, serta dukungan pesan petunjuk atau pesan galat merah.",
		},
		{
			Slug: "invoice", Title: "Invoice / Billing", Subtitle: "Ringkasan tagihan faktur dengan rincian item dan total bayar.", Badge: "ui/faktur",
			StageHTML: `@komponen("ui/faktur", { "nomor": "INV-2026-0042", "tanggal": "17 Desember 2026", "status": "Lunas", "item": "<div class='kv-row'><span class='kv-key'>Paket Bisnis (1 Bulan)</span><span class='kv-val'>Rp 199.000</span></div><div class='kv-row'><span class='kv-key'>Pajak (11%)</span><span class='kv-val'>Rp 21.890</span></div>", "total": "Rp 220.890" })`,
			Code: `&#64;komponen("ui/faktur", { "nomor": "INV-001", "tanggal": "...", "status": "Lunas", "item": "...", "total": "Rp 220.890" })`,
			GuideTitle: "Halaman Tagihan", GuideDesc: "Siap pakai untuk halaman riwayat pembayaran atau konfirmasi pesanan.",
		},
		{
			Slug: "kbd", Title: "Kbd (Keyboard Shortcut)", Subtitle: "Lencana tombol pintasan keyboard untuk dokumentasi dan menu aksi.", Badge: "ui/tombol_pintas",
			StageHTML: `<div style="display:flex;gap:12px;flex-wrap:wrap;align-items:center;">
        <span style="display:inline-flex;align-items:center;gap:6px;">@komponen("ui/tombol_pintas", { "teks": "Ctrl" }) + @komponen("ui/tombol_pintas", { "teks": "K" }) <span class="muted">Pencarian</span></span>
        <span style="display:inline-flex;align-items:center;gap:6px;">@komponen("ui/tombol_pintas", { "teks": "Ctrl" }) + @komponen("ui/tombol_pintas", { "teks": "S" }) <span class="muted">Simpan</span></span>
        <span style="display:inline-flex;align-items:center;gap:6px;">@komponen("ui/tombol_pintas", { "teks": "Esc" }) <span class="muted">Tutup</span></span>
      </div>`,
			Code: `&#64;komponen("ui/tombol_pintas", { "teks": "Ctrl + K" })`,
			GuideTitle: "Pintasan Keyboard", GuideDesc: "Memberi petunjuk tombol pintasan yang jelas di modal pencarian, toolbar, atau menu konteks.",
		},
		{
			Slug: "key-value", Title: "Key-Value List", Subtitle: "Daftar pasangan label dan nilai untuk halaman detail atau profil.", Badge: "ui/daftar_kunci_nilai",
			StageHTML: `<div class="card">@komponen("ui/daftar_kunci_nilai", { "baris": "<div class='kv-row'><span class='kv-key'>Nama Aplikasi</span><span class='kv-val'>Nusantara Web</span></div><div class='kv-row'><span class='kv-key'>Bahasa Aktif</span><span class='kv-val'>8 Bahasa</span></div><div class='kv-row'><span class='kv-key'>Status Peladen</span><span class='kv-val'><span class='badge-ok'>Berjalan</span></span></div>" })</div>`,
			Code: `&#64;komponen("ui/daftar_kunci_nilai", { "baris": "&lt;div class='kv-row'&gt;...&lt;/div&gt;" })`,
			GuideTitle: "Rincian Metadata", GuideDesc: "Lebih rapi daripada tabel saat hanya menampilkan ringkasan atribut satu entitas.",
		},
		{
			Slug: "list-box", Title: "List / DataView", Subtitle: "Daftar item horizontal dengan keterangan singkat, lencana, dan aksi.", Badge: "ui/daftar_item",
			StageHTML: `@komponen("ui/daftar_item", { "baris": "<div class='list-row'><div><strong>Paket Nusantara Pro</strong><div class='muted'>Lisensi komersial &middot; Diperbarui hari ini</div></div><div style='display:flex;align-items:center;gap:10px;'><span class='badge-ok'>Tersedia</span><button type='button' class='btn-outline btn-sm'>Pilih</button></div></div><div class='list-row'><div><strong>Modul QRIS Otomatis</strong><div class='muted'>Integrasi pembayaran instan</div></div><div style='display:flex;align-items:center;gap:10px;'><span class='badge-gold'>Populer</span><button type='button' class='btn-outline btn-sm'>Pilih</button></div></div>" })`,
			Code: `&#64;komponen("ui/daftar_item", { "baris": "&lt;div class='list-row'&gt;...&lt;/div&gt;" })`,
			GuideTitle: "Daftar Katalog", GuideDesc: "Lebih nyaman dibaca daripada tabel ketika tiap baris punya judul, deskripsi, dan tombol aksi.",
		},
		{
			Slug: "media-picker", Title: "Media Picker", Subtitle: "Pilih gambar dari pustaka Media Manager atau unggah berkas baru langsung dari formulir mana saja.", Badge: "ui/pemilih_media",
			StageHTML: `@komponen("ui/pemilih_media", { "id": "mp-demo", "nama": "gambar", "label": "Gambar Konten / Banner", "nilai": "/publik/gambar/garudaku.svg" })`,
			Code: `&#64;komponen("ui/pemilih_media", { "id": "gambar", "nama": "gambar", "label": "Gambar", "nilai": "" })`,
			GuideTitle: "Pemilih Media Terpadu", GuideDesc: "Pasang komponen ini di halaman menu atau formulir mana saja. Pengguna dapat memilih gambar yang sudah ada di Media Manager atau langsung mengunggah gambar baru.",
		},
		{
			Slug: "menubar", Title: "Menubar", Subtitle: "Bilah navigasi horizontal sekunder untuk sub-aplikasi.", Badge: "ui/bilah_menu",
			StageHTML: `@komponen("ui/bilah_menu", { "kiri": "<strong>Nusantara</strong><a href='#m1' class='nav-item'>Beranda</a><a href='#m2' class='nav-item'>Laporan</a><a href='#m3' class='nav-item'>Pengguna</a>", "kanan": "<span class='badge-gold'>v1.0</span>" })`,
			Code: `&#64;komponen("ui/bilah_menu", { "kiri": "...", "kanan": "..." })`,
			GuideTitle: "Navigasi Sekunder", GuideDesc: "Diletakkan di bagian atas modul untuk berpindah antar sub-halaman.",
		},
		{
			Slug: "modal", Title: "Modal Dialog", Subtitle: "Kotak dialog terpusat dengan latar belakang blur.", Badge: "ui/modal",
			StageHTML: `<button type="button" class="btn-gold" onclick="document.getElementById('demo-modal-1').hidden=false">Buka Dialog Modal</button>
      @komponen("ui/modal", { "id": "demo-modal-1", "judul": "Informasi Sistem", "isi": "Ini adalah komponen ui/modal.nusa.gku bawaan Garudaku.", "tutup": "Tutup" })`,
			Code: `&#64;komponen("ui/modal", { "id": "modal-1", "judul": "Judul", "isi": "...", "tutup": "Tutup" })`,
			GuideTitle: "Dialog Fokus", GuideDesc: "Buka dan tutup dengan mengubah properti DOM hidden=false / hidden=true.",
		},
		{
			Slug: "multi-select", Title: "MultiSelect", Subtitle: "Daftar pilihan ganda dengan kotak centang di dalam kotak gulir.", Badge: "ui/daftar_pilih",
			StageHTML: `@komponen("ui/daftar_pilih", { "label": "Pilih Hak Akses", "opsi": "<label class='check-row'><input type='checkbox' checked><span>Akses Dasbor</span></label><label class='check-row'><input type='checkbox' checked><span>Kelola Pengguna</span></label><label class='check-row'><input type='checkbox'><span>Ekspor Laporan</span></label>" })`,
			Code: `&#64;komponen("ui/daftar_pilih", { "label": "Hak Akses", "opsi": "..." })`,
			GuideTitle: "Pilihan Banyak Opsi", GuideDesc: "Menghemat ruang vertikal saat daftar pilihan cukup panjang.",
		},
		{
			Slug: "paginator", Title: "Paginator", Subtitle: "Navigasi halaman Sebelumnya dan Berikutnya beserta info jumlah data.", Badge: "ui/paginasi",
			StageHTML: `<div class="card" style="padding:14px 18px;">@komponen("ui/paginasi", { "info": "Menampilkan 1-10 dari 45 data", "sebelum_href": "#prev", "sebelum_teks": "Sebelumnya", "berikut_href": "#next", "berikut_teks": "Berikutnya" })</div>`,
			Code: `&#64;komponen("ui/paginasi", { "info": "Halaman 1 dari 5", "sebelum_href": "...", "sebelum_teks": "Sebelumnya", "berikut_href": "...", "berikut_teks": "Berikutnya" })`,
			GuideTitle: "Navigasi Halaman Data", GuideDesc: "Pasangkan di bawah DataTable atau Listbox saat jumlah data banyak.",
		},
		{
			Slug: "password", Title: "Password", Subtitle: "Input kata sandi dengan tombol Lihat/Tutup terintegrasi.", Badge: "ui/kata_sandi",
			StageHTML: `@komponen("ui/kata_sandi", { "id": "pw-1", "nama": "sandi", "label": "Kata Sandi", "placeholder": "Masukkan kata sandi..." })`,
			Code: `&#64;komponen("ui/kata_sandi", { "id": "sandi", "nama": "sandi", "label": "Kata Sandi", "placeholder": "..." })`,
			GuideTitle: "Keamanan & Kenyamanan", GuideDesc: "Tombol Lihat/Tutup otomatis terhubung ke aplikasi.js tanpa kode tambahan.",
		},
		{
			Slug: "password-strength", Title: "Password Strength", Subtitle: "Indikator visual tingkat kekuatan kata sandi pengguna.", Badge: "ui/kekuatan_sandi",
			StageHTML: `@komponen("ui/kekuatan_sandi", { "label": "Sangat Kuat", "persen": "90", "catatan": "Mengandung huruf besar, angka, dan simbol." })`,
			Code: `&#64;komponen("ui/kekuatan_sandi", { "label": "Kuat", "persen": "85", "catatan": "..." })`,
			GuideTitle: "Panduan Sandi Aman", GuideDesc: "Membantu pengguna membuat kata sandi yang lebih kuat saat mendaftar.",
		},
		{
			Slug: "pricing-card", Title: "Pricing Card", Subtitle: "Kartu paket harga langganan lengkap dengan lencana populer.", Badge: "ui/kartu_harga",
			StageHTML: `<div class="features-strip">
        @komponen("ui/kartu_harga", { "paket": "Pemula", "lencana": "", "harga": "Gratis", "periode": "/ selamanya", "fitur": "<span>&#10003; 1 Proyek Aktif</span><span>&#10003; 70 Komponen UI</span>", "href": "#pilih", "varian_tombol": "btn-outline", "tombol": "Mulai Gratis" })
        @komponen("ui/kartu_harga", { "paket": "Bisnis", "lencana": "Populer", "harga": "Rp 199rb", "periode": "/ bulan", "fitur": "<span>&#10003; Proyek Tanpa Batas</span><span>&#10003; Dukungan Prioritas</span>", "href": "#pilih", "varian_tombol": "btn-gold", "tombol": "Pilih Paket" })
      </div>`,
			Code: `&#64;komponen("ui/kartu_harga", { "paket": "Bisnis", "lencana": "Populer", "harga": "Rp 199rb", "periode": "/ bulan", "fitur": "...", "href": "#", "varian_tombol": "btn-gold", "tombol": "Pilih" })`,
			GuideTitle: "Halaman Penawaran", GuideDesc: "Soroti paket unggulan dengan properti lencana dan tombol btn-gold.",
		},
		{
			Slug: "product-card", Title: "Product Card", Subtitle: "Kartu produk katalog lengkap dengan kategori, stok, harga, dan tombol beli.", Badge: "ui/kartu_produk",
			StageHTML: `<div class="features-strip">
        @komponen("ui/kartu_produk", { "kategori": "Lisensi", "stok": "Tersedia", "nama": "Tema Nusantara Pro", "deskripsi": "Paket komponen lengkap siap produksi.", "harga": "Rp 299.000", "tombol": "Beli" })
        @komponen("ui/kartu_produk", { "kategori": "Ekstensi", "stok": "Terbatas", "nama": "Modul QRIS", "deskripsi": "Integrasi pembayaran otomatis.", "harga": "Rp 149.000", "tombol": "Beli" })
      </div>`,
			Code: `&#64;komponen("ui/kartu_produk", { "kategori": "Lisensi", "stok": "Tersedia", "nama": "...", "deskripsi": "...", "harga": "Rp 299.000", "tombol": "Beli" })`,
			GuideTitle: "Katalog E-Commerce", GuideDesc: "Menampilkan ringkasan produk yang siap ditambahkan ke keranjang.",
		},
		{
			Slug: "profile-card", Title: "Profile Card", Subtitle: "Kartu ringkas anggota tim atau pengguna aktif dengan status.", Badge: "ui/kartu_profil",
			StageHTML: `@komponen("ui/kartu_profil", { "inisial": "AG", "nama": "Admin Garudaku", "peran": "Administrator Sistem", "status": "Aktif" })`,
			Code: `&#64;komponen("ui/kartu_profil", { "inisial": "AG", "nama": "Admin", "peran": "Admin", "status": "Aktif" })`,
			GuideTitle: "Kartu Anggota", GuideDesc: "Ideal untuk daftar tim, penulis artikel, atau kontak penanggung jawab.",
		},
		{
			Slug: "progress-bar", Title: "Progress Bar", Subtitle: "Bilah persentase progres dengan varian warna emas, hijau, dan merah.", Badge: "ui/progres",
			StageHTML: `<div style="display:flex;flex-direction:column;gap:14px;">
        @komponen("ui/progres", { "label": "Kesiapan Proyek", "persen": "85", "varian": "" })
        @komponen("ui/progres", { "label": "Unggahan Selesai", "persen": "100", "varian": "ok" })
        @komponen("ui/progres", { "label": "Kuota Hampir Penuh", "persen": "92", "varian": "err" })
      </div>`,
			Code: `&#64;komponen("ui/progres", { "label": "Progres", "persen": "85", "varian": "ok" })`,
			GuideTitle: "Indikator Penyelesaian", GuideDesc: "Gunakan varian kosong untuk emas, ok untuk hijau, dan err untuk peringatan batas.",
		},
		{
			Slug: "radio-button", Title: "Radio Button", Subtitle: "Pilihan tunggal dari beberapa opsi dengan deskripsi singkat.", Badge: "ui/radio",
			StageHTML: `<div style="display:flex;flex-direction:column;gap:8px;">
        @komponen("ui/radio", { "id": "rb-1", "nama": "mode", "nilai": "cepat", "label": "Mode Kompilasi Cepat", "deskripsi": "Cocok untuk pengembangan harian." })
        @komponen("ui/radio", { "id": "rb-2", "nama": "mode", "nilai": "rilis", "label": "Mode Rilis Produksi", "deskripsi": "Optimasi ukuran binary dan kecepatan penuh." })
      </div>`,
			Code: `&#64;komponen("ui/radio", { "id": "r1", "nama": "mode", "nilai": "cepat", "label": "Cepat", "deskripsi": "..." })`,
			GuideTitle: "Pilihan Eksklusif", GuideDesc: "Pastikan properti nama sama untuk setiap opsi dalam satu grup.",
		},
		{
			Slug: "rating", Title: "Rating", Subtitle: "Tampilan penilaian bintang 1 sampai 5.", Badge: "ui/peringkat",
			StageHTML: `@komponen("ui/peringkat", { "label": "Penilaian Pelanggan (4 dari 5)", "bintang": "<span>&#9733;</span><span>&#9733;</span><span>&#9733;</span><span>&#9733;</span><span style='color:var(--border)'>&#9733;</span>" })`,
			Code: `&#64;komponen("ui/peringkat", { "label": "Rating", "bintang": "..." })`,
			GuideTitle: "Ulasan & Skor", GuideDesc: "Menampilkan skor kepuasan secara visual pada kartu produk atau ulasan.",
		},
		{
			Slug: "search-input", Title: "Search Input", Subtitle: "Kolom pencarian modern lengkap dengan ikon kaca pembesar.", Badge: "ui/pencarian",
			StageHTML: `@komponen("ui/pencarian", { "id": "sr-1", "nama": "cari", "label": "Pencarian Cepat", "placeholder": "Cari nama pengguna, email, atau SKU..." })`,
			Code: `&#64;komponen("ui/pencarian", { "id": "cari", "nama": "cari", "label": "Cari", "placeholder": "Ketik kata kunci..." })`,
			GuideTitle: "Filter & Pencarian", GuideDesc: "Dapat dipasangkan di atas DataTable atau di dalam Toolbar.",
		},
		{
			Slug: "select", Title: "Select / Dropdown", Subtitle: "Daftar pilihan menurun standar dengan gaya tema terpadu.", Badge: "ui/pilihan",
			StageHTML: `@komponen("ui/pilihan", { "id": "sl-1", "nama": "peran", "label": "Peran Pengguna", "opsi": "<option value='admin'>Administrator</option><option value='editor'>Editor</option><option value='viewer'>Viewer</option>", "petunjuk": "Pilih tingkat akses pengguna." })`,
			Code: `&#64;komponen("ui/pilihan", { "id": "peran", "nama": "peran", "label": "Peran", "opsi": "&lt;option&gt;...&lt;/option&gt;" })`,
			GuideTitle: "Pilihan Terbatas", GuideDesc: "Menjaga konsistensi input ketika pilihan sudah ditentukan.",
		},
		{
			Slug: "select-button", Title: "Select Button", Subtitle: "Tombol segmen interaktif untuk memilih mode tampilan atau filter.", Badge: "ui/tombol_pilih",
			StageHTML: `@komponen("ui/tombol_pilih", { "opsi": "<button type='button' class='btn-gold btn-sm'>Semua</button><button type='button' class='btn-ghost btn-sm'>Aktif</button><button type='button' class='btn-ghost btn-sm'>Arsip</button>" })`,
			Code: `&#64;komponen("ui/tombol_pilih", { "opsi": "&lt;button class='btn-gold btn-sm'&gt;Semua&lt;/button&gt;..." })`,
			GuideTitle: "Filter Segmen Interaktif", GuideDesc: "Klik salah satu tombol untuk memindahkan sorotan aktif secara langsung.",
		},
		{
			Slug: "session-list", Title: "Session List", Subtitle: "Daftar perangkat aktif untuk memantau keamanan akun.", Badge: "ui/daftar_sesi",
			StageHTML: `@komponen("ui/daftar_sesi", { "baris": "<div class='list-row'><div><strong>Windows &middot; Chrome</strong><div class='muted'>Jakarta, ID &middot; Aktif sekarang</div></div><span class='badge-ok'>Perangkat Ini</span></div><div class='list-row'><div><strong>Android &middot; Aplikasi Mobile</strong><div class='muted'>Bandung, ID &middot; 2 jam lalu</div></div><button type='button' class='btn-outline btn-sm'>Keluarkan</button></div>" })`,
			Code: `&#64;komponen("ui/daftar_sesi", { "baris": "..." })`,
			GuideTitle: "Keamanan Akun", GuideDesc: "Memudahkan pengguna melihat sesi login aktif pada halaman Profil/Keamanan.",
		},
		{
			Slug: "skeleton", Title: "Skeleton", Subtitle: "Placeholder animasi shimmer saat data sedang dimuat.", Badge: "ui/kerangka",
			StageHTML: `<div style="display:flex;flex-direction:column;gap:10px;">
        @komponen("ui/kerangka", { "tinggi": "18px", "lebar": "45%" })
        @komponen("ui/kerangka", { "tinggi": "14px", "lebar": "100%" })
        @komponen("ui/kerangka", { "tinggi": "14px", "lebar": "75%" })
      </div>`,
			Code: `&#64;komponen("ui/kerangka", { "tinggi": "16px", "lebar": "80%" })`,
			GuideTitle: "Mengurangi Kedipan Layar", GuideDesc: "Memberi gambaran bentuk konten sebelum respons API selesai dimuat.",
		},
		{
			Slug: "slider", Title: "Slider", Subtitle: "Penggeser rentang nilai numerik yang diperbarui secara langsung.", Badge: "ui/rentang",
			StageHTML: `@komponen("ui/rentang", { "id": "rng-1", "nama": "volume", "label": "Volume Notifikasi", "min": "0", "maks": "100", "nilai": "65" })`,
			Code: `&#64;komponen("ui/rentang", { "id": "vol", "nama": "vol", "label": "Volume", "min": "0", "maks": "100", "nilai": "65" })`,
			GuideTitle: "Input Rentang Live", GuideDesc: "Geser pengontrol untuk melihat angka lencana di kanan atas berubah otomatis.",
		},
		{
			Slug: "spinner", Title: "Spinner", Subtitle: "Indikator pemuatan berputar CSS murni yang sangat ringan.", Badge: "ui/pemintal",
			StageHTML: `@komponen("ui/pemintal", { "label": "Memuat data dari peladen..." })`,
			Code: `&#64;komponen("ui/pemintal", { "label": "Memuat..." })`,
			GuideTitle: "Indikator Proses", GuideDesc: "Tampilkan saat proses penyimpanan atau sinkronisasi sedang berlangsung.",
		},
		{
			Slug: "split-button", Title: "Split Button", Subtitle: "Tombol aksi utama yang digabung dengan panah opsi tambahan.", Badge: "ui/tombol_pisah",
			StageHTML: `@komponen("ui/tombol_pisah", { "teks": "Ekspor Data", "varian": "btn-outline btn-sm" })`,
			Code: `&#64;komponen("ui/tombol_pisah", { "teks": "Ekspor", "varian": "btn-outline btn-sm" })`,
			GuideTitle: "Aksi Utama + Opsi", GuideDesc: "Menghemat ruang saat ada satu aksi default dan beberapa variasi format.",
		},
		{
			Slug: "splitter", Title: "Splitter", Subtitle: "Pembagi area dua panel berdampingan secara responsif.", Badge: "ui/pembagi_panel",
			StageHTML: `@komponen("ui/pembagi_panel", { "kiri": "<strong>Panel Kiri</strong><p class='muted' style='margin-top:4px;'>Daftar kategori atau navigasi item.</p>", "kanan": "<strong>Panel Kanan</strong><p class='muted' style='margin-top:4px;'>Pratinjau atau detail item yang dipilih.</p>" })`,
			Code: `&#64;komponen("ui/pembagi_panel", { "kiri": "...", "kanan": "..." })`,
			GuideTitle: "Tata Letak Master-Detail", GuideDesc: "Otomatis menumpuk vertikal pada layar ponsel agar tetap mudah dibaca.",
		},
		{
			Slug: "stat-card", Title: "Stat Card", Subtitle: "Kartu metrik KPI dasbor dengan nilai besar dan lencana tren.", Badge: "ui/kartu_statistik",
			StageHTML: `<div class="features-strip">
        @komponen("ui/kartu_statistik", { "label": "Total Pengguna", "nilai": "1.284", "tren": "+12%", "varian_tren": "badge-ok" })
        @komponen("ui/kartu_statistik", { "label": "Pendapatan", "nilai": "Rp 48jt", "tren": "Bulan ini", "varian_tren": "badge-gold" })
      </div>`,
			Code: `&#64;komponen("ui/kartu_statistik", { "label": "Pengguna", "nilai": "1.284", "tren": "+12%", "varian_tren": "badge-ok" })`,
			GuideTitle: "Sorotan Angka Utama", GuideDesc: "Letakkan di baris teratas halaman Dasbor untuk ringkasan performa cepat.",
		},
		{
			Slug: "steps", Title: "Steps / Stepper", Subtitle: "Indikator tahapan berurutan untuk formulir multi-langkah.", Badge: "ui/langkah",
			StageHTML: `<div class="card">@komponen("ui/langkah", { "item": "<div class='step-item aktif'><span class='step-num'>1</span><span>Akun</span></div><div class='step-item'><span class='step-num'>2</span><span>Profil</span></div><div class='step-item'><span class='step-num'>3</span><span>Konfirmasi</span></div>" })</div>`,
			Code: `&#64;komponen("ui/langkah", { "item": "&lt;div class='step-item aktif'&gt;...&lt;/div&gt;" })`,
			GuideTitle: "Alur Bertahap", GuideDesc: "Membantu pengguna mengetahui di tahap mana mereka berada dan berapa langkah tersisa.",
		},
		{
			Slug: "switch", Title: "Switch / Toggle", Subtitle: "Saklar on/off taktil untuk halaman pengaturan.", Badge: "ui/saklar",
			StageHTML: `@komponen("ui/saklar", { "id": "sw-1", "nama": "notif", "label": "Notifikasi Email Otomatis", "deskripsi": "Kirim ringkasan aktivitas mingguan ke email Anda." })`,
			Code: `&#64;komponen("ui/saklar", { "id": "notif", "nama": "notif", "label": "Notifikasi", "deskripsi": "..." })`,
			GuideTitle: "Pengaturan Langsung", GuideDesc: "Cocok untuk mengaktifkan atau menonaktifkan fitur secara instan.",
		},
		{
			Slug: "tabs", Title: "Tabs", Subtitle: "Navigasi tab interaktif untuk memisahkan konten dalam satu halaman.", Badge: "ui/tab",
			StageHTML: `@komponen("ui/tab", { "item": "<a href='#t1' class='tab-item aktif'>Umum</a><a href='#t2' class='tab-item'>Keamanan</a><a href='#t3' class='tab-item'>Integrasi</a>" })`,
			Code: `&#64;komponen("ui/tab", { "item": "&lt;a href='#t1' class='tab-item aktif'&gt;Umum&lt;/a&gt;..." })`,
			GuideTitle: "Perpindahan Tampilan", GuideDesc: "Klik tab mana saja untuk memindahkan garis bawah emas aktif secara otomatis.",
		},
		{
			Slug: "terminal", Title: "Terminal", Subtitle: "Kotak perintah CLI gelap kontras tinggi untuk dokumentasi teknis.", Badge: "ui/terminal",
			StageHTML: `@komponen("ui/terminal", { "judul": "garudaku-cli", "isi": "$ garudaku proyek baru aplikasiku\n$ cd aplikasiku\n$ garudaku migrasi jalankan --pasokan\n$ garudaku jalankan" })`,
			Code: `&#64;komponen("ui/terminal", { "judul": "cli", "isi": "$ garudaku jalankan" })`,
			GuideTitle: "Menampilkan Perintah CLI", GuideDesc: "Membuat instruksi terminal mudah dibedakan dari teks paragraf biasa.",
		},
		{
			Slug: "textarea", Title: "Textarea", Subtitle: "Kolom teks multi-baris untuk deskripsi, alamat, atau catatan.", Badge: "ui/area_teks",
			StageHTML: `@komponen("ui/area_teks", { "id": "ta-1", "nama": "catatan", "label": "Catatan Tambahan", "baris": "3", "placeholder": "Tulis deskripsi lengkap di sini...", "petunjuk": "Maksimal 500 karakter." })`,
			Code: `&#64;komponen("ui/area_teks", { "id": "catatan", "nama": "catatan", "label": "Catatan", "baris": "3", "placeholder": "..." })`,
			GuideTitle: "Teks Panjang", GuideDesc: "Dapat ditarik vertikal oleh pengguna jika membutuhkan ruang ketik lebih luas.",
		},
		{
			Slug: "timeline", Title: "Timeline", Subtitle: "Linimasa vertikal untuk riwayat aktivitas atau tahapan rilis.", Badge: "ui/lini_masa",
			StageHTML: `@komponen("ui/lini_masa", { "item": "<div class='timeline-item'><span class='timeline-dot'></span><strong>Proyek Dibuat</strong><div class='muted'>Struktur awal Nusantara dibangkitkan.</div></div><div class='timeline-item'><span class='timeline-dot'></span><strong>Migrasi Selesai</strong><div class='muted'>Tabel pengguna, sesi, dan cache siap.</div></div><div class='timeline-item'><span class='timeline-dot'></span><strong>Server Berjalan</strong><div class='muted'>Aplikasi siap menerima permintaan HTTP.</div></div>" })`,
			Code: `&#64;komponen("ui/lini_masa", { "item": "&lt;div class='timeline-item'&gt;...&lt;/div&gt;" })`,
			GuideTitle: "Riwayat Kronologis", GuideDesc: "Ideal untuk log aktivitas pengguna, pelacakan pesanan, atau catatan perubahan.",
		},
		{
			Slug: "toast", Title: "Toast", Subtitle: "Notifikasi singkat yang dapat ditutup langsung oleh pengguna.", Badge: "ui/toast",
			StageHTML: `@komponen("ui/toast", { "id": "demo-toast-1", "judul": "Perubahan Tersimpan", "pesan": "Pengaturan bahasa dan tema Anda telah diperbarui.", "tutup": "Tutup" })`,
			Code: `&#64;komponen("ui/toast", { "id": "toast-1", "judul": "Berhasil", "pesan": "...", "tutup": "Tutup" })`,
			GuideTitle: "Pemberitahuan Singkat", GuideDesc: "Tombol Tutup otomatis menyembunyikan toast tanpa perlu menulis skrip tambahan.",
		},
		{
			Slug: "toolbar", Title: "Toolbar", Subtitle: "Bilah alat untuk menempatkan tombol aksi utama dan filter data.", Badge: "ui/bilah_alat",
			StageHTML: `@komponen("ui/bilah_alat", { "kiri": "<button type='button' class='btn-gold btn-sm'>+ Tambah Baru</button><button type='button' class='btn-outline btn-sm'>Impor CSV</button>", "kanan": "<span class='muted'>Menampilkan 24 item</span>" })`,
			Code: `&#64;komponen("ui/bilah_alat", { "kiri": "...", "kanan": "..." })`,
			GuideTitle: "Kepala Tabel / Daftar", GuideDesc: "Letakkan tepat di atas tabel data untuk aksi Tambah, Ekspor, atau pencarian.",
		},
		{
			Slug: "tooltip", Title: "Tooltip", Subtitle: "Keterangan melayang saat kursor diarahkan ke elemen.", Badge: "ui/tooltip",
			StageHTML: `@komponen("ui/tooltip", { "teks": "Arahkan Kursor ke Sini", "petunjuk": "Informasi singkat muncul saat kursor diarahkan" })`,
			Code: `&#64;komponen("ui/tooltip", { "teks": "Info", "petunjuk": "Keterangan singkat" })`,
			GuideTitle: "Bantuan Kontekstual", GuideDesc: "Menjelaskan fungsi tombol tanpa membuat tampilan penuh oleh teks.",
		},
		{
			Slug: "tree", Title: "Tree", Subtitle: "Hierarki folder dan berkas bersarang yang bisa dibuka-tutup.", Badge: "ui/pohon",
			StageHTML: `<div class="card">@komponen("ui/pohon", { "item": "<details open><summary>&#128193; sumber</summary><div class='tree-children'><details open><summary>&#128193; model</summary><div class='tree-children'><div class='tree-leaf'>pengguna.gku</div><div class='tree-leaf'>pengaturan.gku</div></div></details><div class='tree-leaf'>utama.gku</div></div></details><details><summary>&#128193; tampilan</summary><div class='tree-children'><div class='tree-leaf'>tata-letak/main.nusa.gku</div><div class='tree-leaf'>komponen/ui/tombol.nusa.gku</div></div></details>" })</div>`,
			Code: `&#64;komponen("ui/pohon", { "item": "&lt;details open&gt;...&lt;/details&gt;" })`,
			GuideTitle: "Struktur Bertingkat", GuideDesc: "Menggunakan elemen native details sehingga ringan dan bebas dependensi.",
		},
	}
}

func bangunRuteKomponenGku() string {
	var b strings.Builder
	for _, item := range daftarHalamanKomponen() {
		fileName := strings.ReplaceAll(item.Slug, "-", "_") + ".nusa.gku"
		b.WriteString(fmt.Sprintf("    ruteKomp(\"/dasbor/komponen/%s\", %q, \"komponen/main/komponen/%s\")\n", item.Slug, item.Title, fileName))
	}
	return b.String()
}

func bangunSubmenuKomponenHtml() string {
	var b strings.Builder
	for _, item := range daftarHalamanKomponen() {
		b.WriteString(fmt.Sprintf("          <a href=\"/dasbor/komponen/%s\" class=\"sidebar-sublink\">%s</a>\n", item.Slug, item.Title))
	}
	return b.String()
}

func tulisHalamanKomponen(kompMainDir string) {
	dir := filepath.Join(kompMainDir, "komponen")
	_ = os.MkdirAll(dir, 0755)
	for _, item := range daftarHalamanKomponen() {
		fileName := strings.ReplaceAll(item.Slug, "-", "_") + ".nusa.gku"
		content := fmt.Sprintf(`<section class="dash-stack">
  @komponen("ui/kepala_halaman", { "judul": %q, "subjudul": %q, "aksi": "<span class='badge-gold'>%s</span>" })
  <div class="ui-panel">
    <div class="ui-panel-head">
      <div>
        <div class="card-title">Pratinjau Komponen</div>
        <p class="muted">%s</p>
      </div>
      <span class="badge-neutral">%s</span>
    </div>
    <div class="ui-stage">
      %s
    </div>
    <div class="ui-code-footer">
      <code>%s</code>
      <button type="button" class="btn-outline btn-sm btn-copy">Salin</button>
    </div>
  </div>
  <div class="card" style="display:flex;flex-direction:column;gap:6px;">
    <div class="card-title">%s</div>
    <p class="muted">%s</p>
  </div>
</section>
`, item.Title, item.Subtitle, item.Badge, item.Subtitle, item.Badge, item.StageHTML, item.Code, item.GuideTitle, item.GuideDesc)
		_ = os.WriteFile(filepath.Join(dir, fileName), []byte(content), 0644)
	}
}

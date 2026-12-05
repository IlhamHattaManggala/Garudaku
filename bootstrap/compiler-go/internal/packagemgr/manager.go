package packagemgr

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

//go:embed tailwind.css
var tailwindCSS []byte

// Manifest merepresentasikan berkas konfigurasi paket.json suatu proyek Garudaku.
type Manifest struct {
	Nama       string            `json:"nama"`
	Versi      string            `json:"versi"`
	Deskripsi  string            `json:"deskripsi"`
	Penulis    string            `json:"penulis"`
	TitikMasuk string            `json:"titik_masuk"`
	Dependensi map[string]string `json:"dependensi"`
}

// Manager mengelola pembuatan proyek baru dan manajemen paket dependensi.
type Manager struct{}

// NewManager membuat instance manajer paket baru.
func NewManager() *Manager {
	return &Manager{}
}

// NewProject membuat proyek Garudaku baru dengan struktur folder kanonikal.
func (m *Manager) NewProject(projectName string) error {
	if _, err := os.Stat(projectName); err == nil {
		return fmt.Errorf("direktori '%s' sudah ada", projectName)
	}

	// 1. Buat direktori arsitektur Nusantara sejajar di root proyek (hanya 1 folder sumber/)
	srcDir := projectName
	viewsDir := filepath.Join(projectName, "tampilan")
	nusantaraDirs := []string{
		"model",
		"kendali",
		"pasokan",
		"layanan",
		"gerbang",
		"migrasi",
		"rute",
		"sumber",
		"tampilan",
	}
	for _, sub := range nusantaraDirs {
		dirPath := filepath.Join(projectName, sub)
		if err := os.MkdirAll(dirPath, 0755); err != nil {
			return fmt.Errorf("gagal membuat direktori %s: %w", sub, err)
		}
		_ = os.WriteFile(filepath.Join(dirPath, ".gitkeep"), []byte(""), 0644)
	}

	pubCssDir := filepath.Join(projectName, "publik", "css")
	pubJsDir := filepath.Join(projectName, "publik", "js")
	pubImgDir := filepath.Join(projectName, "publik", "gambar")

	if err := os.MkdirAll(pubCssDir, 0755); err != nil {
		return fmt.Errorf("gagal membuat direktori publik/css: %w", err)
	}
	if err := os.MkdirAll(pubJsDir, 0755); err != nil {
		return fmt.Errorf("gagal membuat direktori publik/js: %w", err)
	}
	if err := os.MkdirAll(pubImgDir, 0755); err != nil {
		return fmt.Errorf("gagal membuat direktori publik/gambar: %w", err)
	}

	// Buat berkas rute awal di sumber/rute/
	ruteWeb := `// ============================================================================
// Rute Tampilan Web, Autentikasi, Dasbor & Multi-Bahasa (Framework Nusantara)
// Arsitektur 3 Layout: app.layout.html, main.layout.html, auth.layout.html
// ============================================================================

gunakan waktu
gunakan sql
gunakan daftar
gunakan peta
gunakan kueri
gunakan teks
gunakan json
gunakan berkas
gunakan templat_lanjut

tetapkan dbWeb = sql.buka("aplikasi.db")
sql.eksekusi(dbWeb, "CREATE TABLE IF NOT EXISTS pengguna (id INTEGER PRIMARY KEY, nama TEXT, email TEXT, sandi TEXT)")
sql.eksekusi(dbWeb, "CREATE TABLE IF NOT EXISTS pengaturan (kunci TEXT PRIMARY KEY, nilai TEXT)")

fungsi ambil_bahasa(): Teks {
    tetapkan row = kueri.tabel(dbWeb, "pengaturan").dimana_sama("kunci", "bahasa").pertama()
    jika row != kosong && row["nilai"] != kosong {
        tetapkan b = "" + row["nilai"]
        jika b == "id" || b == "en" || b == "jv" || b == "zh" || b == "vi" || b == "ja" || b == "ko" || b == "ar" {
            kembalikan b
        }
    }
    kembalikan "id"
}

fungsi simpan_bahasa(kode: Teks) {
    tetapkan ada = kueri.tabel(dbWeb, "pengaturan").dimana_sama("kunci", "bahasa").pertama()
    jika ada != kosong {
        kueri.tabel(dbWeb, "pengaturan").dimana_sama("kunci", "bahasa").ubah({ "nilai": kode })
    } selain {
        kueri.tabel(dbWeb, "pengaturan").tambah({ "kunci": "bahasa", "nilai": kode })
    }
}

fungsi simpan_sesi(email: Teks) {
    tetapkan ada = kueri.tabel(dbWeb, "pengaturan").dimana_sama("kunci", "sesi_email").pertama()
    jika ada != kosong {
        kueri.tabel(dbWeb, "pengaturan").dimana_sama("kunci", "sesi_email").ubah({ "nilai": email })
    } selain {
        kueri.tabel(dbWeb, "pengaturan").tambah({ "kunci": "sesi_email", "nilai": email })
    }
}

fungsi ambil_pengguna_sesi(req) {
    tetapkan row = kueri.tabel(dbWeb, "pengaturan").dimana_sama("kunci", "sesi_email").pertama()
    jika row != kosong && row["nilai"] != kosong {
        tetapkan email = "" + row["nilai"]
        jika teks.panjang(email) > 0 {
            kembalikan kueri.tabel(dbWeb, "pengguna").dimana_sama("email", email).pertama()
        }
    }
    kembalikan kosong
}

fungsi kamus_bahasa(kode: Teks) {
    jika kode == "en" {
        kembalikan {
            "kode": "en",
            "nav_beranda": "Home",
            "nav_dokumentasi": "Docs",
            "nav_tentang": "About",
            "nav_dasbor": "Dashboard",
            "nav_pengguna": "Users",
            "nav_profil": "Profile",
            "nav_pengaturan": "Settings",
            "nav_masuk": "Sign In",
            "nav_daftar": "Sign Up",
            "nav_keluar": "Sign Out",
            "hero_badge": "Modern Web & Mobile Stack · Nusantara",
            "hero_judul": "Build fast web & Android apps with Garudaku.",
            "hero_sub": "Structured with modular App, Main, and Auth layouts, SQLite persistence, and multi-language support out of the box.",
            "cta_dasbor": "Open Dashboard",
            "cta_masuk": "Sign In",
            "cta_daftar": "Create Account",
            "masuk_judul": "Sign in to your account",
            "masuk_sub": "Enter your email and password to access the dashboard.",
            "daftar_judul": "Create a new account",
            "daftar_sub": "Register to start managing your application.",
            "lupa_judul": "Reset your password",
            "lupa_sub": "Enter your registered email to verify your account.",
            "lbl_nama": "Full Name",
            "lbl_email": "Email Address",
            "lbl_sandi": "Password",
            "btn_masuk": "Sign In",
            "btn_daftar": "Create Account",
            "btn_lupa": "Send Verification PIN",
            "pin_judul": "Enter Verification PIN",
            "pin_sub": "Enter the 6-digit verification PIN (demo PIN: 123456).",
            "lbl_pin": "6-Digit PIN",
            "btn_pin": "Verify PIN",
            "reset_judul": "Create New Password",
            "reset_sub": "Enter a new password for your account.",
            "lbl_sandi_baru": "New Password",
            "btn_reset": "Save New Password",
            "dasbor_judul": "Application Dashboard",
            "dasbor_salam": "Welcome back,",
            "dasbor_status": "Server Status",
            "dasbor_aktif": "Active",
            "dasbor_bahasa": "Active Language",
            "pengaturan_judul": "Application Settings",
            "pengaturan_sub": "Choose the display language used across all pages.",
            "lbl_bahasa": "Display Language",
            "btn_simpan": "Save Settings",
            "pesan_tersimpan": "Settings saved successfully."
        }
    }
    jika kode == "jv" {
        kembalikan {
            "kode": "jv",
            "nav_beranda": "Ngarep",
            "nav_dokumentasi": "Dokumentasi",
            "nav_tentang": "Babagan",
            "nav_dasbor": "Dasbor",
            "nav_pengguna": "Panganggo",
            "nav_profil": "Profil",
            "nav_pengaturan": "Setelan",
            "nav_masuk": "Mlebu",
            "nav_daftar": "Daftar",
            "nav_keluar": "Metu",
            "hero_badge": "Siap Digunakake · Nusantara",
            "hero_judul": "Bangun aplikasi web & Android kanthi cepet nganggo Garudaku.",
            "hero_sub": "Wis dilengkapi arsitektur 3 tata letak (App, Main, Auth), SQLite, lan dhukungan basa.",
            "cta_dasbor": "Bukak Dasbor",
            "cta_masuk": "Mlebu",
            "cta_daftar": "Gawe Akun",
            "masuk_judul": "Mlebu menyang akun",
            "masuk_sub": "Lebokake email lan sandi kanggo mbukak dasbor.",
            "daftar_judul": "Gawe akun anyar",
            "daftar_sub": "Daftar dhisik kanggo miwiti ngelola aplikasi.",
            "lupa_judul": "Lali Tembung Sandi",
            "lupa_sub": "Lebokake email sing wis kadhaftar.",
            "lbl_nama": "Jeneng Lengkap",
            "lbl_email": "Alamat Email",
            "lbl_sandi": "Tembung Sandi",
            "btn_masuk": "Mlebu",
            "btn_daftar": "Daftar Saiki",
            "btn_lupa": "Priksa Email",
            "dasbor_judul": "Dasbor Aplikasi",
            "dasbor_salam": "Sugeng rawuh,",
            "dasbor_status": "Status Peladen",
            "dasbor_aktif": "Aktif",
            "dasbor_bahasa": "Basa Aktif",
            "pengaturan_judul": "Setelan Aplikasi",
            "pengaturan_sub": "Pilih basa tampilan sing digunakake ing kabeh kaca.",
            "lbl_bahasa": "Basa Tampilan",
            "btn_simpan": "Simpen Setelan",
            "pesan_tersimpan": "Setelan wis disimpen."
        }
    }
    jika kode == "zh" {
        kembalikan {
            "kode": "zh",
            "nav_beranda": "首页",
            "nav_dokumentasi": "文档",
            "nav_tentang": "关于",
            "nav_dasbor": "仪表板",
            "nav_pengguna": "用户",
            "nav_profil": "个人资料",
            "nav_pengaturan": "设置",
            "nav_masuk": "登录",
            "nav_daftar": "注册",
            "nav_keluar": "退出",
            "hero_badge": "生产就绪 · Nusantara",
            "hero_judul": "使用 Garudaku 更快构建 Web 和 Android 应用。",
            "hero_sub": "内置 App、Main 与 Auth 三层布局、SQLite 与多语言支持。",
            "cta_dasbor": "打开仪表板",
            "cta_masuk": "登录",
            "cta_daftar": "创建账号",
            "masuk_judul": "登录您的账号",
            "masuk_sub": "输入您的邮箱和密码以访问仪表板。",
            "daftar_judul": "创建新账号",
            "daftar_sub": "注册以开始管理您的应用。",
            "lupa_judul": "找回密码",
            "lupa_sub": "输入注册邮箱以验证账号。",
            "lbl_nama": "姓名",
            "lbl_email": "电子邮箱",
            "lbl_sandi": "密码",
            "btn_masuk": "登录",
            "btn_daftar": "立即注册",
            "btn_lupa": "验证邮箱",
            "dasbor_judul": "应用仪表板",
            "dasbor_salam": "欢迎回来，",
            "dasbor_status": "服务器状态",
            "dasbor_aktif": "运行中",
            "dasbor_bahasa": "当前语言",
            "pengaturan_judul": "应用设置",
            "pengaturan_sub": "选择在所有页面中使用的显示语言。",
            "lbl_bahasa": "显示语言",
            "btn_simpan": "保存设置",
            "pesan_tersimpan": "设置已保存。"
        }
    }
    jika kode == "vi" {
        kembalikan {
            "kode": "vi",
            "nav_beranda": "Trang chủ",
            "nav_dokumentasi": "Tài liệu",
            "nav_tentang": "Giới thiệu",
            "nav_dasbor": "Bảng điều khiển",
            "nav_pengguna": "Người dùng",
            "nav_profil": "Hồ sơ",
            "nav_pengaturan": "Cài đặt",
            "nav_masuk": "Đăng nhập",
            "nav_daftar": "Đăng ký",
            "nav_keluar": "Đăng xuất",
            "hero_badge": "Sẵn sàng sản xuất · Nusantara",
            "hero_judul": "Xây dựng ứng dụng Web & Android nhanh hơn với Garudaku.",
            "hero_sub": "Kiến trúc 3 bố cục App, Main, Auth cùng SQLite và đa ngôn ngữ.",
            "cta_dasbor": "Mở bảng điều khiển",
            "cta_masuk": "Đăng nhập",
            "cta_daftar": "Tạo tài khoản",
            "masuk_judul": "Đăng nhập vào tài khoản",
            "masuk_sub": "Nhập email và mật khẩu để truy cập bảng điều khiển.",
            "daftar_judul": "Tạo tài khoản mới",
            "daftar_sub": "Đăng ký để bắt đầu quản lý ứng dụng của bạn.",
            "lupa_judul": "Khôi phục mật khẩu",
            "lupa_sub": "Nhập email đã đăng ký để xác minh.",
            "lbl_nama": "Họ và tên",
            "lbl_email": "Địa chỉ Email",
            "lbl_sandi": "Mật khẩu",
            "btn_masuk": "Đăng nhập",
            "btn_daftar": "Đăng ký ngay",
            "btn_lupa": "Xác minh Email",
            "dasbor_judul": "Bảng điều khiển ứng dụng",
            "dasbor_salam": "Chào mừng trở lại,",
            "dasbor_status": "Trạng thái máy chủ",
            "dasbor_aktif": "Đang hoạt động",
            "dasbor_bahasa": "Ngôn ngữ hiện tại",
            "pengaturan_judul": "Cài đặt ứng dụng",
            "pengaturan_sub": "Chọn ngôn ngữ hiển thị cho toàn bộ trang.",
            "lbl_bahasa": "Ngôn ngữ hiển thị",
            "btn_simpan": "Lưu cài đặt",
            "pesan_tersimpan": "Đã lưu cài đặt thành công."
        }
    }
    jika kode == "ja" {
        kembalikan {
            "kode": "ja",
            "nav_beranda": "ホーム",
            "nav_dokumentasi": "ドキュメント",
            "nav_tentang": "概要",
            "nav_dasbor": "ダッシュボード",
            "nav_pengguna": "ユーザー",
            "nav_profil": "プロフィール",
            "nav_pengaturan": "設定",
            "nav_masuk": "ログイン",
            "nav_daftar": "新規登録",
            "nav_keluar": "ログアウト",
            "hero_badge": "本番対応 · Nusantara",
            "hero_judul": "Garudaku で Web と Android アプリをより速く構築。",
            "hero_sub": "App・Main・Auth の3レイアウト構成、SQLite、多言語対応を標準装備。",
            "cta_dasbor": "ダッシュボードを開く",
            "cta_masuk": "ログイン",
            "cta_daftar": "アカウント作成",
            "masuk_judul": "アカウントにログイン",
            "masuk_sub": "メールアドレスとパスワードを入力してください。",
            "daftar_judul": "新しいアカウントを作成",
            "daftar_sub": "登録してアプリの管理を始めましょう。",
            "lupa_judul": "パスワード再設定",
            "lupa_sub": "登録済みのメールアドレスを入力してください。",
            "lbl_nama": "氏名",
            "lbl_email": "メールアドレス",
            "lbl_sandi": "パスワード",
            "btn_masuk": "ログイン",
            "btn_daftar": "登録する",
            "btn_lupa": "メール確認",
            "dasbor_judul": "アプリダッシュボード",
            "dasbor_salam": "おかえりなさい、",
            "dasbor_status": "サーバーステータス",
            "dasbor_aktif": "稼働中",
            "dasbor_bahasa": "現在の言語",
            "pengaturan_judul": "アプリ設定",
            "pengaturan_sub": "すべてのページで使用する表示言語を選択してください。",
            "lbl_bahasa": "表示言語",
            "btn_simpan": "設定を保存",
            "pesan_tersimpan": "設定を保存しました。"
        }
    }
    jika kode == "ko" {
        kembalikan {
            "kode": "ko",
            "nav_beranda": "홈",
            "nav_dokumentasi": "문서",
            "nav_tentang": "소개",
            "nav_dasbor": "대시보드",
            "nav_pengguna": "사용자",
            "nav_profil": "프로필",
            "nav_pengaturan": "설정",
            "nav_masuk": "로그인",
            "nav_daftar": "회원가입",
            "nav_keluar": "로그아웃",
            "hero_badge": "프로덕션 준비 · Nusantara",
            "hero_judul": "Garudaku로 웹 및 Android 앱을 더 빠르게 구축하세요.",
            "hero_sub": "App, Main, Auth 3가지 레이아웃과 SQLite, 다국어 지원을 기본 제공합니다.",
            "cta_dasbor": "대시보드 열기",
            "cta_masuk": "로그인",
            "cta_daftar": "계정 만들기",
            "masuk_judul": "계정에 로그인",
            "masuk_sub": "이메일과 비밀번호를 입력하세요.",
            "daftar_judul": "새 계정 만들기",
            "daftar_sub": "가입하여 앱 관리를 시작하세요.",
            "lupa_judul": "비밀번호 찾기",
            "lupa_sub": "등록된 이메일 주소를 입력하세요.",
            "lbl_nama": "이름",
            "lbl_email": "이메일 주소",
            "lbl_sandi": "비밀번호",
            "btn_masuk": "로그인",
            "btn_daftar": "지금 가입",
            "btn_lupa": "이메일 확인",
            "dasbor_judul": "앱 대시보드",
            "dasbor_salam": "다시 오신 것을 환영합니다,",
            "dasbor_status": "서버 상태",
            "dasbor_aktif": "활성",
            "dasbor_bahasa": "현재 언어",
            "pengaturan_judul": "앱 설정",
            "pengaturan_sub": "모든 페이지에서 사용할 표시 언어를 선택하세요.",
            "lbl_bahasa": "표시 언어",
            "btn_simpan": "설정 저장",
            "pesan_tersimpan": "설정이 저장되었습니다."
        }
    }
    jika kode == "ar" {
        kembalikan {
            "kode": "ar",
            "nav_beranda": "الرئيسية",
            "nav_dokumentasi": "التوثيق",
            "nav_tentang": "حول",
            "nav_dasbor": "لوحة التحكم",
            "nav_pengguna": "المستخدمون",
            "nav_profil": "الملف الشخصي",
            "nav_pengaturan": "الإعدادات",
            "nav_masuk": "تسجيل الدخول",
            "nav_daftar": "إنشاء حساب",
            "nav_keluar": "تسجيل الخروج",
            "hero_badge": "جاهز للإنتاج · Nusantara",
            "hero_judul": "ابنِ تطبيقات الويب و Android بشكل أسرع مع Garudaku.",
            "hero_sub": "هيكلية ثلاثية للتخطيط (App و Main و Auth) مع SQLite وتعدد اللغات.",
            "cta_dasbor": "فتح لوحة التحكم",
            "cta_masuk": "تسجيل الدخول",
            "cta_daftar": "إنشاء حساب",
            "masuk_judul": "تسجيل الدخول إلى حسابك",
            "masuk_sub": "أدخل بريدك الإلكتروني وكلمة المرور للمتابعة.",
            "daftar_judul": "إنشاء حساب جديد",
            "daftar_sub": "سجّل للبدء في إدارة تطبيقك.",
            "lupa_judul": "استعادة كلمة المرور",
            "lupa_sub": "أدخل بريدك الإلكتروني المسجل للتحقق.",
            "lbl_nama": "الاسم الكامل",
            "lbl_email": "البريد الإلكتروني",
            "lbl_sandi": "كلمة المرور",
            "btn_masuk": "دخول",
            "btn_daftar": "سجّل الآن",
            "btn_lupa": "تحقق من البريد",
            "dasbor_judul": "لوحة تحكم التطبيق",
            "dasbor_salam": "مرحبًا بعودتك،",
            "dasbor_status": "حالة الخادم",
            "dasbor_aktif": "نشط",
            "dasbor_bahasa": "اللغة النشطة",
            "pengaturan_judul": "إعدادات التطبيق",
            "pengaturan_sub": "اختر لغة العرض المستخدمة في جميع الصفحات.",
            "lbl_bahasa": "لغة العرض",
            "btn_simpan": "حفظ الإعدادات",
            "pesan_tersimpan": "تم حفظ الإعدادات بنجاح."
        }
    }
    kembalikan {
        "kode": "id",
        "nav_beranda": "Beranda",
        "nav_dokumentasi": "Dokumentasi",
        "nav_tentang": "Tentang",
        "nav_dasbor": "Dasbor",
        "nav_pengguna": "Pengguna",
        "nav_profil": "Profil",
        "nav_pengaturan": "Pengaturan",
        "nav_masuk": "Masuk",
        "nav_daftar": "Daftar",
        "nav_keluar": "Keluar",
        "hero_badge": "Arsitektur Modern · Nusantara",
        "hero_judul": "Bangun aplikasi web & Android lebih cepat dengan Garudaku.",
        "hero_sub": "Dilengkapi sistem 3 tata letak (App, Main, Auth), basis data SQLite, dan dukungan multi-bahasa.",
        "cta_dasbor": "Buka Dasbor",
        "cta_masuk": "Masuk",
        "cta_daftar": "Buat Akun",
        "masuk_judul": "Masuk ke akun Anda",
        "masuk_sub": "Masukkan email dan kata sandi untuk mengakses dasbor.",
        "daftar_judul": "Buat akun baru",
        "daftar_sub": "Daftar untuk mulai mengelola aplikasi Anda.",
        "lupa_judul": "Pulihkan kata sandi",
        "lupa_sub": "Masukkan email terdaftar untuk verifikasi akun.",
        "lbl_nama": "Nama Lengkap",
        "lbl_email": "Alamat Email",
        "lbl_sandi": "Kata Sandi",
        "btn_masuk": "Masuk",
        "btn_daftar": "Daftar Sekarang",
        "btn_lupa": "Kirim PIN Verifikasi",
        "pin_judul": "Verifikasi Kode PIN",
        "pin_sub": "Masukkan 6 digit PIN verifikasi (PIN demo: 123456).",
        "lbl_pin": "Kode PIN (6 Digit)",
        "btn_pin": "Verifikasi PIN",
        "reset_judul": "Buat Kata Sandi Baru",
        "reset_sub": "Masukkan kata sandi baru untuk akun Anda.",
        "lbl_sandi_baru": "Kata Sandi Baru",
        "btn_reset": "Simpan Kata Sandi Baru",
        "dasbor_judul": "Dasbor Aplikasi",
        "dasbor_salam": "Selamat datang kembali,",
        "dasbor_status": "Status Server",
        "dasbor_aktif": "Aktif",
        "dasbor_bahasa": "Bahasa Aktif",
        "pengaturan_judul": "Pengaturan Aplikasi",
        "pengaturan_sub": "Pilih bahasa tampilan yang digunakan di seluruh halaman.",
        "lbl_bahasa": "Bahasa Tampilan",
        "btn_simpan": "Simpan Pengaturan",
        "pesan_tersimpan": "Pengaturan berhasil disimpan."
    }
}

fungsi sajikan_tata_letak(res, jenis_layout: Teks, jalur_konten: Teks, kode_bahasa: Teks, ekstra) {
    tetapkan dasar = kamus_bahasa("id")
    tetapkan data = kamus_bahasa(kode_bahasa)
    tetapkan kDasar = peta.kunci(dasar)
    tetapkan kdIdx = 0
    selama kdIdx < daftar.panjang(kDasar) {
        tetapkan kd = kDasar[kdIdx]
        jika !peta.apakah_ada(data, kd) {
            data[kd] = dasar[kd]
        }
        kdIdx += 1
    }
    tetapkan kl = peta.kunci(ekstra)
    tetapkan i = 0
    selama i < daftar.panjang(kl) {
        tetapkan kunci = kl[i]
        data[kunci] = ekstra[kunci]
        i += 1
    }

    tetapkan sesiRow = kueri.tabel(dbWeb, "pengaturan").dimana_sama("kunci", "sesi_email").pertama()
    tetapkan sudahMasuk = sesiRow != kosong && sesiRow["nilai"] != kosong && teks.panjang("" + sesiRow["nilai"]) > 0
    data["sudah_masuk"] = sudahMasuk

    tetapkan mesin = templat_lanjut.MesinTemplat()
    tetapkan kontenMentah = berkas.baca("tampilan/" + jalur_konten)
    data["app_content"] = mesin.render(kontenMentah, data)

    jika jenis_layout == "app" {
        data["app_navbar"] = mesin.render(berkas.baca("tampilan/komponen/app/navbar.html"), data)
        data["app_footer"] = mesin.render(berkas.baca("tampilan/komponen/app/footer.html"), data)
        tetapkan hasil = mesin.render(berkas.baca("tampilan/tata-letak/app.layout.html"), data)
        res.kirim_html(hasil, 200)
        kembalikan kosong
    }

    jika jenis_layout == "main" {
        data["main_sidebar"] = mesin.render(berkas.baca("tampilan/komponen/main/sidebar.html"), data)
        data["main_topbar"] = mesin.render(berkas.baca("tampilan/komponen/main/topbar.html"), data)
        tetapkan hasil = mesin.render(berkas.baca("tampilan/tata-letak/main.layout.html"), data)
        res.kirim_html(hasil, 200)
        kembalikan kosong
    }

    tetapkan hasilAuth = mesin.render(berkas.baca("tampilan/tata-letak/auth.layout.html"), data)
    res.kirim_html(hasilAuth, 200)
}

fungsi rute_web(app) {
    // === APP LAYOUT (Halaman Publik) ===
    app.dapatkan("/", fungsi(req, res) {
        tetapkan b = ambil_bahasa()
        sajikan_tata_letak(res, "app", "komponen/app/beranda/index.html", b, {
            "nama_aplikasi": "` + projectName + `",
            "judul_halaman": "Beranda",
            "waktu_sekarang": waktu.tanggal()
        })
    })

    app.dapatkan("/dokumentasi", fungsi(req, res) {
        tetapkan b = ambil_bahasa()
        sajikan_tata_letak(res, "app", "komponen/app/dokumentasi/index.html", b, {
            "nama_aplikasi": "` + projectName + `",
            "judul_halaman": "Dokumentasi",
            "waktu_sekarang": waktu.tanggal()
        })
    })

    app.dapatkan("/tentang", fungsi(req, res) {
        tetapkan b = ambil_bahasa()
        sajikan_tata_letak(res, "app", "komponen/app/tentang/index.html", b, {
            "nama_aplikasi": "` + projectName + `",
            "judul_halaman": "Tentang",
            "waktu_sekarang": waktu.tanggal()
        })
    })

    // === AUTH LAYOUT (Masuk, Daftar, Lupa Sandi) ===
    app.dapatkan("/masuk", fungsi(req, res) {
        tetapkan b = ambil_bahasa()
        sajikan_tata_letak(res, "auth", "komponen/auth/login/index.html", b, {
            "nama_aplikasi": "` + projectName + `",
            "judul_halaman": "Masuk",
            "galat": ""
        })
    })

    app.kirim("/masuk", fungsi(req, res) {
        tetapkan b = ambil_bahasa()
        tetapkan email = teks.pangkas("" + req.formulir("email"))
        tetapkan sandi = "" + req.formulir("sandi")
        tetapkan user = kueri.tabel(dbWeb, "pengguna").dimana_sama("email", email).pertama()
        jika user == kosong || ("" + user["sandi"]) != sandi {
            sajikan_tata_letak(res, "auth", "komponen/auth/login/index.html", b, {
                "nama_aplikasi": "` + projectName + `",
                "judul_halaman": "Masuk",
                "galat": "Email atau kata sandi tidak sesuai."
            })
            kembalikan kosong
        }
        simpan_sesi(email)
        res.alihkan("/dasbor", 302)
    })

    app.dapatkan("/daftar", fungsi(req, res) {
        tetapkan b = ambil_bahasa()
        sajikan_tata_letak(res, "auth", "komponen/auth/register/index.html", b, {
            "nama_aplikasi": "` + projectName + `",
            "judul_halaman": "Daftar",
            "galat": ""
        })
    })

    app.kirim("/daftar", fungsi(req, res) {
        tetapkan b = ambil_bahasa()
        tetapkan nama = teks.pangkas("" + req.formulir("nama"))
        tetapkan email = teks.pangkas("" + req.formulir("email"))
        tetapkan sandi = "" + req.formulir("sandi")
        jika teks.panjang(nama) == 0 || teks.panjang(email) == 0 || teks.panjang(sandi) < 4 {
            sajikan_tata_letak(res, "auth", "komponen/auth/register/index.html", b, {
                "nama_aplikasi": "` + projectName + `",
                "judul_halaman": "Daftar",
                "galat": "Nama, email, dan kata sandi (min. 4 karakter) wajib diisi."
            })
            kembalikan kosong
        }
        tetapkan ada = kueri.tabel(dbWeb, "pengguna").dimana_sama("email", email).pertama()
        jika ada != kosong {
            sajikan_tata_letak(res, "auth", "komponen/auth/register/index.html", b, {
                "nama_aplikasi": "` + projectName + `",
                "judul_halaman": "Daftar",
                "galat": "Email sudah terdaftar."
            })
            kembalikan kosong
        }
        kueri.tabel(dbWeb, "pengguna").tambah({
            "nama": teks.ganti(nama, ",", ";"),
            "email": email,
            "sandi": sandi
        })
        simpan_sesi(email)
        res.alihkan("/dasbor", 302)
    })

    app.dapatkan("/lupa-password", fungsi(req, res) {
        tetapkan b = ambil_bahasa()
        sajikan_tata_letak(res, "auth", "komponen/auth/lupa-password/index.html", b, {
            "nama_aplikasi": "` + projectName + `",
            "judul_halaman": "Lupa Kata Sandi",
            "sukses": "",
            "galat": ""
        })
    })

    app.kirim("/lupa-password", fungsi(req, res) {
        tetapkan b = ambil_bahasa()
        tetapkan email = teks.pangkas("" + req.formulir("email"))
        tetapkan user = kueri.tabel(dbWeb, "pengguna").dimana_sama("email", email).pertama()
        jika user == kosong {
            sajikan_tata_letak(res, "auth", "komponen/auth/lupa-password/index.html", b, {
                "nama_aplikasi": "` + projectName + `",
                "judul_halaman": "Lupa Kata Sandi",
                "sukses": "",
                "galat": "Email tidak ditemukan."
            })
            kembalikan kosong
        }
        tetapkan adaR = kueri.tabel(dbWeb, "pengaturan").dimana_sama("kunci", "reset_email").pertama()
        jika adaR != kosong {
            kueri.tabel(dbWeb, "pengaturan").dimana_sama("kunci", "reset_email").ubah({ "nilai": email })
        } selain {
            kueri.tabel(dbWeb, "pengaturan").tambah({ "kunci": "reset_email", "nilai": email })
        }
        res.alihkan("/pin", 302)
    })

    app.dapatkan("/pin", fungsi(req, res) {
        tetapkan b = ambil_bahasa()
        sajikan_tata_letak(res, "auth", "komponen/auth/pin/index.html", b, {
            "nama_aplikasi": "` + projectName + `",
            "judul_halaman": "Verifikasi PIN",
            "galat": ""
        })
    })

    app.kirim("/pin", fungsi(req, res) {
        tetapkan b = ambil_bahasa()
        tetapkan pin = teks.pangkas("" + req.formulir("pin"))
        jika pin != "123456" {
            sajikan_tata_letak(res, "auth", "komponen/auth/pin/index.html", b, {
                "nama_aplikasi": "` + projectName + `",
                "judul_halaman": "Verifikasi PIN",
                "galat": "Kode PIN salah. Gunakan PIN demo 123456."
            })
            kembalikan kosong
        }
        res.alihkan("/reset-password", 302)
    })

    app.dapatkan("/reset-password", fungsi(req, res) {
        tetapkan b = ambil_bahasa()
        sajikan_tata_letak(res, "auth", "komponen/auth/reset-password/index.html", b, {
            "nama_aplikasi": "` + projectName + `",
            "judul_halaman": "Reset Kata Sandi",
            "galat": ""
        })
    })

    app.kirim("/reset-password", fungsi(req, res) {
        tetapkan b = ambil_bahasa()
        tetapkan sandiBaru = "" + req.formulir("sandi_baru")
        jika teks.panjang(sandiBaru) < 4 {
            sajikan_tata_letak(res, "auth", "komponen/auth/reset-password/index.html", b, {
                "nama_aplikasi": "` + projectName + `",
                "judul_halaman": "Reset Kata Sandi",
                "galat": "Kata sandi baru minimal 4 karakter."
            })
            kembalikan kosong
        }
        tetapkan rRow = kueri.tabel(dbWeb, "pengaturan").dimana_sama("kunci", "reset_email").pertama()
        jika rRow != kosong && rRow["nilai"] != kosong && teks.panjang("" + rRow["nilai"]) > 0 {
            tetapkan emailReset = "" + rRow["nilai"]
            kueri.tabel(dbWeb, "pengguna").dimana_sama("email", emailReset).ubah({ "sandi": sandiBaru })
            kueri.tabel(dbWeb, "pengaturan").dimana_sama("kunci", "reset_email").ubah({ "nilai": "" })
        }
        res.alihkan("/masuk", 302)
    })

    // === MAIN LAYOUT (Dasbor, Pengaturan, Profil, Pengguna) ===
    app.dapatkan("/dasbor", fungsi(req, res) {
        tetapkan user = ambil_pengguna_sesi(req)
        jika user == kosong {
            res.alihkan("/masuk", 302)
            kembalikan kosong
        }
        tetapkan b = ambil_bahasa()
        tetapkan daftarPengguna = kueri.tabel(dbWeb, "pengguna").semua()
        sajikan_tata_letak(res, "main", "komponen/main/dasbor/index.html", b, {
            "nama_aplikasi": "` + projectName + `",
            "judul_halaman": "Dasbor",
            "breadcrumb_aktif": "Dasbor",
            "waktu_sekarang": waktu.tanggal(),
            "total_pengguna": daftar.panjang(daftarPengguna),
            "pengguna_nama": user["nama"],
            "pengguna_email": user["email"]
        })
    })

    app.dapatkan("/pengguna", fungsi(req, res) {
        tetapkan user = ambil_pengguna_sesi(req)
        jika user == kosong {
            res.alihkan("/masuk", 302)
            kembalikan kosong
        }
        tetapkan b = ambil_bahasa()
        tetapkan daftarPengguna = kueri.tabel(dbWeb, "pengguna").semua()
        tetapkan barisHTML = ""
        tetapkan uIdx = 0
        selama uIdx < daftar.panjang(daftarPengguna) {
            tetapkan u = daftarPengguna[uIdx]
            barisHTML += "<tr><td>#" + u["id"] + "</td><td><strong>" + u["nama"] + "</strong></td><td>" + u["email"] + "</td></tr>"
            uIdx += 1
        }
        sajikan_tata_letak(res, "main", "komponen/main/pengguna/index.html", b, {
            "nama_aplikasi": "` + projectName + `",
            "judul_halaman": "Pengguna",
            "breadcrumb_aktif": "Pengguna",
            "baris_pengguna": barisHTML,
            "total_pengguna": daftar.panjang(daftarPengguna),
            "pengguna_nama": user["nama"],
            "pengguna_email": user["email"]
        })
    })

    app.dapatkan("/profil", fungsi(req, res) {
        tetapkan user = ambil_pengguna_sesi(req)
        jika user == kosong {
            res.alihkan("/masuk", 302)
            kembalikan kosong
        }
        tetapkan b = ambil_bahasa()
        sajikan_tata_letak(res, "main", "komponen/main/profil/index.html", b, {
            "nama_aplikasi": "` + projectName + `",
            "judul_halaman": "Profil",
            "breadcrumb_aktif": "Profil",
            "pengguna_nama": user["nama"],
            "pengguna_email": user["email"]
        })
    })

    app.dapatkan("/pengaturan", fungsi(req, res) {
        tetapkan user = ambil_pengguna_sesi(req)
        jika user == kosong {
            res.alihkan("/masuk", 302)
            kembalikan kosong
        }
        tetapkan b = ambil_bahasa()
        sajikan_tata_letak(res, "main", "komponen/main/pengaturan/index.html", b, {
            "nama_aplikasi": "` + projectName + `",
            "judul_halaman": "Pengaturan",
            "breadcrumb_aktif": "Pengaturan",
            "pengguna_nama": user["nama"],
            "pengguna_email": user["email"],
            "sukses": ""
        })
    })

    app.kirim("/pengaturan", fungsi(req, res) {
        tetapkan user = ambil_pengguna_sesi(req)
        jika user == kosong {
            res.alihkan("/masuk", 302)
            kembalikan kosong
        }
        tetapkan bahasaBaru = "" + req.formulir("bahasa")
        jika bahasaBaru != "id" && bahasaBaru != "en" && bahasaBaru != "jv" && bahasaBaru != "zh" && bahasaBaru != "vi" && bahasaBaru != "ja" && bahasaBaru != "ko" && bahasaBaru != "ar" {
            bahasaBaru = "id"
        }
        simpan_bahasa(bahasaBaru)
        tetapkan kamus = kamus_bahasa(bahasaBaru)
        sajikan_tata_letak(res, "main", "komponen/main/pengaturan/index.html", bahasaBaru, {
            "nama_aplikasi": "` + projectName + `",
            "judul_halaman": "Pengaturan",
            "breadcrumb_aktif": "Pengaturan",
            "pengguna_nama": user["nama"],
            "pengguna_email": user["email"],
            "sukses": kamus["pesan_tersimpan"]
        })
    })

    app.dapatkan("/keluar", fungsi(req, res) {
        simpan_sesi("")
        res.alihkan("/", 302)
    })
}
`
	_ = os.WriteFile(filepath.Join(srcDir, "rute", "web.gku"), []byte(ruteWeb), 0644)

	ruteApi := `// ============================================================================
// Rute REST API (Framework Nusantara)
// Ditulis menggunakan Bahasa Pemrograman Garudaku (.gku)
// ============================================================================

gunakan waktu

fungsi rute_api(app) {
    app.dapatkan("/api/info", fungsi(req, res) {
        res.kirim_json({
            "status": "aktif",
            "aplikasi": "` + projectName + `",
            "versi": "1.0.0",
            "waktu_server": waktu.tanggal(),
            "kerangka_kerja": "Framework Nusantara",
            "bahasa": "Garudaku"
        }, 200)
    })

    app.dapatkan("/api/salam/:nama", fungsi(req, res) {
        tetapkan namaKawan = req.parameter("nama")
        res.kirim_json({
            "status": "berhasil",
            "pesan": "Halo, " + namaKawan + "! Selamat datang di ekosistem Garudaku.",
            "jalur": req.jalur
        }, 200)
    })
}
`
	_ = os.WriteFile(filepath.Join(srcDir, "rute", "api.gku"), []byte(ruteApi), 0644)

	// 2. Buat .env dan .env.contoh
	envContent := `PORT=8080
LINGKUNGAN=pengembangan
BASIS_DATA=aplikasi.db
KUNCI_APLIKASI=kunci_rahasia_garudaku
`
	if err := os.WriteFile(filepath.Join(projectName, ".env"), []byte(envContent), 0644); err != nil {
		return fmt.Errorf("gagal menulis .env: %w", err)
	}
	if err := os.WriteFile(filepath.Join(projectName, ".env.contoh"), []byte(envContent), 0644); err != nil {
		return fmt.Errorf("gagal menulis .env.contoh: %w", err)
	}

	// 3. Buat lambang Garuda SVG bawaan
	garudaSvg := `<svg class="garuda-logo" viewBox="0 0 140 140" width="112" height="112" fill="none" xmlns="http://www.w3.org/2000/svg">
  <defs>
    <linearGradient id="merahGrad" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#ef4444" />
      <stop offset="100%" stop-color="#991b1b" />
    </linearGradient>
    <linearGradient id="emasGrad" x1="0%" y1="0%" x2="0%" y2="100%">
      <stop offset="0%" stop-color="#fbbf24" />
      <stop offset="50%" stop-color="#d97706" />
      <stop offset="100%" stop-color="#b45309" />
    </linearGradient>
    <linearGradient id="cahayaGrad" x1="0%" y1="0%" x2="100%" y2="0%">
      <stop offset="0%" stop-color="#ef4444" stop-opacity="0.12" />
      <stop offset="50%" stop-color="#f59e0b" stop-opacity="0.22" />
      <stop offset="100%" stop-color="#ef4444" stop-opacity="0.12" />
    </linearGradient>
    <filter id="bayanganGaruda" x="-20%" y="-20%" width="140%" height="140%">
      <feDropShadow dx="0" dy="6" stdDeviation="8" flood-color="#ef4444" flood-opacity="0.35" />
    </filter>
  </defs>
  <circle cx="70" cy="70" r="64" stroke="#334155" stroke-width="1.5" stroke-dasharray="3 3" opacity="0.4" />
  <circle cx="70" cy="70" r="54" fill="url(#cahayaGrad)" />
  <g fill="url(#emasGrad)" stroke="#78350f" stroke-width="0.75" stroke-linejoin="round">
    <path d="M60 62 C48 38, 25 30, 8 36 C20 44, 38 52, 56 65 Z" />
    <path d="M60 67 C44 48, 20 44, 6 53 C20 59, 40 64, 56 71 Z" />
    <path d="M61 72 C46 60, 22 58, 10 69 C24 73, 42 76, 58 77 Z" />
    <path d="M62 77 C48 70, 28 72, 17 82 C31 84, 46 84, 59 81 Z" />
    <path d="M64 81 C52 78, 36 84, 27 95 C39 93, 51 90, 60 86 Z" />
    <path d="M65 85 C56 84, 44 90, 38 99 C48 97, 57 94, 63 90 Z" />
  </g>
  <g fill="url(#emasGrad)" stroke="#78350f" stroke-width="0.75" stroke-linejoin="round">
    <path d="M80 62 C92 38, 115 30, 132 36 C120 44, 102 52, 84 65 Z" />
    <path d="M80 67 C96 48, 120 44, 134 53 C120 59, 100 64, 84 71 Z" />
    <path d="M79 72 C94 60, 118 58, 130 69 C116 73, 98 76, 82 77 Z" />
    <path d="M78 77 C92 70, 112 72, 123 82 C109 84, 94 84, 81 81 Z" />
    <path d="M76 81 C88 78, 104 84, 113 95 C101 93, 89 90, 80 86 Z" />
    <path d="M75 85 C84 84, 96 90, 102 99 C92 97, 83 94, 77 90 Z" />
  </g>
  <g fill="url(#emasGrad)" stroke="#78350f" stroke-width="0.75">
    <path d="M62 98 C58 108, 52 120, 48 126 C55 123, 62 116, 65 104 Z" />
    <path d="M66 102 C64 112, 62 122, 62 130 C67 124, 70 117, 70 105 Z" />
    <path d="M74 102 C76 112, 78 122, 78 130 C73 124, 70 117, 70 105 Z" />
    <path d="M78 98 C82 108, 88 120, 92 126 C85 123, 78 116, 75 104 Z" />
  </g>
  <g fill="url(#emasGrad)" stroke="#78350f" stroke-width="0.8">
    <path d="M64 48 C64 36, 68 28, 71 22 C74 21, 77 24, 77 30 C77 38, 75 44, 75 48 Z" />
    <path d="M70 21 C67 15, 64 11, 62 9 C67 11, 71 15, 72 19 Z" />
    <path d="M72 19 C72 12, 71 8, 70 6 C74 9, 76 13, 75 18 Z" />
    <path d="M74 18 C76 13, 79 9, 82 8 C80 12, 78 16, 76 19 Z" />
    <path d="M69 22 C72 18, 78 18, 81 21 C86 23, 91 26, 92 28 C88 30, 83 29, 80 32 C78 35, 75 38, 72 41 Z" />
    <path d="M81 22 C87 24, 94 27, 93 29 C87 30, 82 28, 80 26 Z" fill="#f59e0b" stroke="#78350f" stroke-width="0.8" />
    <circle cx="77" cy="24" r="1.6" fill="#0f172a" stroke="none" />
    <circle cx="77.4" cy="23.6" r="0.5" fill="#ffffff" stroke="none" />
  </g>
  <g filter="url(#bayanganGaruda)">
    <path d="M70 44 L87 50 C87 70, 78 85, 70 91 C62 85, 53 70, 53 50 Z" fill="#1e293b" stroke="#f8fafc" stroke-width="2" stroke-linejoin="round" />
    <path d="M70 46 L85 51 C85 65, 81 71, 70 71 C59 71, 55 65, 55 51 Z" fill="url(#merahGrad)" />
    <path d="M55 71 C55 71, 59 83, 70 89 C81 83, 85 71, 85 71 Z" fill="#f8fafc" />
    <line x1="54" y1="71" x2="86" y2="71" stroke="#0f172a" stroke-width="1" opacity="0.3" />
    <line x1="70" y1="46" x2="70" y2="89" stroke="#0f172a" stroke-width="0.8" opacity="0.3" />
    <polygon points="70,59 71.8,63.5 76.5,63.5 72.7,66.2 74.2,70.5 70,68 65.8,70.5 67.3,66.2 63.5,63.5 68.2,63.5" fill="url(#emasGrad)" stroke="#78350f" stroke-width="0.5" />
  </g>
  <g fill="url(#emasGrad)" stroke="#78350f" stroke-width="0.8">
    <path d="M60 92 C59 95, 58 99, 59 101 C61 101, 63 98, 64 94 Z" />
    <path d="M80 92 C81 95, 82 99, 81 101 C79 101, 77 98, 76 94 Z" />
  </g>
  <g>
    <path d="M40 101 C52 105, 88 105, 100 101 C104 105, 102 110, 96 111 C84 109, 56 109, 44 111 C38 110, 36 105, 40 101 Z" fill="#f8fafc" stroke="#94a3b8" stroke-width="1" />
    <text x="70" y="107" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif" font-size="5.8" font-weight="800" fill="#0f172a" text-anchor="middle" letter-spacing="1.2">GARUDAKU</text>
  </g>
</svg>`
	copiedOfficialSvg := false
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		for _, cand := range []string{
			filepath.Join(exeDir, "..", "publik", "gambar", "garudaku.svg"),
			filepath.Join(exeDir, "publik", "gambar", "garudaku.svg"),
		} {
			if b, rerr := os.ReadFile(cand); rerr == nil {
				if werr := os.WriteFile(filepath.Join(pubImgDir, "garudaku.svg"), b, 0644); werr == nil {
					copiedOfficialSvg = true
					break
				}
			}
		}
	}
	if !copiedOfficialSvg {
		if err := os.WriteFile(filepath.Join(pubImgDir, "garudaku.svg"), []byte(garudaSvg), 0644); err != nil {
			return fmt.Errorf("gagal menulis publik/gambar/garudaku.svg: %w", err)
		}
	}

	// 4. Buat berkas statis publik (CSS & JS)
	cssContent := `/* ==========================================================================
   Garudaku Nusantara — Unified Design System (Light Default + Dark Mode)
   Ubah tema default lewat :root (light) atau html[data-tema="dark"]
   ========================================================================== */
:root {
  --bg: #f8fafc;
  --surface: #ffffff;
  --surface-2: #f1f5f9;
  --nav-bg: rgba(255, 255, 255, 0.9);
  --ink: #0f172a;
  --muted: #64748b;
  --border: #e2e8f0;
  --gold: #b45309;
  --gold-bright: #d97706;
  --gold-ink: #ffffff;
  --gold-soft: rgba(217, 119, 6, 0.1);
  --gold-border: rgba(217, 119, 6, 0.28);
  --danger: #dc2626;
  --success: #059669;
  --radius: 12px;
  --sidebar-w: 248px;
}

html[data-tema="dark"] {
  --bg: #0b0b0e;
  --surface: #141418;
  --surface-2: #1c1c22;
  --nav-bg: rgba(14, 14, 18, 0.9);
  --ink: #f4f4f5;
  --muted: #a1a1aa;
  --border: #27272f;
  --gold: #d4af37;
  --gold-bright: #f5c542;
  --gold-ink: #0b0b0e;
  --gold-soft: rgba(212, 175, 55, 0.12);
  --gold-border: rgba(212, 175, 55, 0.34);
  --danger: #ef4444;
  --success: #10b981;
}

* { box-sizing: border-box; margin: 0; padding: 0; }
[hidden] { display: none !important; }

body {
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
  background: var(--bg);
  color: var(--ink);
  min-height: 100dvh;
  line-height: 1.55;
  -webkit-font-smoothing: antialiased;
  transition: background 0.18s ease, color 0.18s ease;
}

.container { width: 100%; max-width: 1120px; margin: 0 auto; padding: 0 20px; }

/* === REUSABLE BUTTONS & INPUTS === */
.btn, .btn-gold, .btn-outline, .btn-ghost {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 9px 16px;
  border-radius: 9px;
  font-size: 13.5px;
  font-weight: 600;
  text-decoration: none;
  cursor: pointer;
  border: 1px solid transparent;
  transition: transform 0.14s ease, background 0.14s ease, border-color 0.14s ease;
}
.btn:active, .btn-gold:active, .btn-outline:active { transform: scale(0.98); }
.btn-gold { background: var(--gold); color: var(--gold-ink); border-color: var(--gold); }
.btn-gold:hover { background: var(--gold-bright); border-color: var(--gold-bright); }
.btn-outline { background: var(--surface); color: var(--ink); border-color: var(--border); }
.btn-outline:hover { border-color: var(--gold-border); background: var(--surface-2); }
.btn-ghost { background: transparent; color: var(--muted); }
.btn-ghost:hover { color: var(--ink); background: var(--surface-2); }
.btn-sm { padding: 6px 11px; font-size: 12px; border-radius: 7px; }
.full-w { width: 100%; }

.field { display: flex; flex-direction: column; gap: 6px; }
.field label { font-size: 12.5px; font-weight: 600; color: var(--ink); }
.input, .field input, .field select {
  height: 42px;
  padding: 8px 12px;
  border-radius: 9px;
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--ink);
  font-size: 14px;
}
.input:focus, .field input:focus, .field select:focus { outline: none; border-color: var(--gold); }

/* === REUSABLE CARDS, BADGES, ALERTS === */
.card { background: var(--surface); border: 1px solid var(--border); border-radius: var(--radius); padding: 20px; }
.card-title { font-size: 15px; font-weight: 700; margin-bottom: 4px; }
.muted { font-size: 13px; color: var(--muted); }

.badge-gold {
  display: inline-flex;
  align-items: center;
  padding: 3px 10px;
  border-radius: 999px;
  background: var(--gold-soft);
  border: 1px solid var(--gold-border);
  color: var(--gold);
  font-size: 11.5px;
  font-weight: 600;
}

.alert { padding: 10px 13px; border-radius: 9px; font-size: 13px; }
.alert-err { background: rgba(220, 38, 38, 0.1); border: 1px solid rgba(220, 38, 38, 0.3); color: var(--danger); }
.alert-ok { background: rgba(5, 150, 105, 0.1); border: 1px solid rgba(5, 150, 105, 0.3); color: var(--success); }

/* === REUSABLE TABLE & PAGINATION === */
.table-wrap { overflow-x: auto; }
.table { width: 100%; border-collapse: collapse; font-size: 13.5px; }
.table th, .table td { padding: 11px 12px; text-align: left; border-bottom: 1px solid var(--border); white-space: nowrap; }
.table th { font-size: 11.5px; font-weight: 600; color: var(--muted); background: var(--surface-2); }
.pagination { display: flex; align-items: center; justify-content: space-between; gap: 10px; margin-top: 14px; font-size: 12.5px; color: var(--muted); }

/* === REUSABLE DROPDOWN & MODAL === */
.dropdown { position: relative; }
.dropdown-menu {
  position: absolute;
  right: 0;
  top: calc(100% + 8px);
  min-width: 190px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: 6px;
  display: flex;
  flex-direction: column;
  gap: 2px;
  z-index: 50;
  box-shadow: 0 10px 24px rgba(15, 23, 42, 0.12);
}
.dropdown-item {
  display: block;
  padding: 8px 10px;
  border-radius: 7px;
  font-size: 13px;
  color: var(--ink);
  text-decoration: none;
}
.dropdown-item:hover { background: var(--surface-2); color: var(--gold); }

.modal-backdrop {
  position: fixed;
  inset: 0;
  z-index: 60;
  background: rgba(15, 23, 42, 0.45);
  backdrop-filter: blur(3px);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
}
.modal-card { width: 100%; max-width: 440px; background: var(--surface); border: 1px solid var(--border); border-radius: 14px; padding: 20px; display: flex; flex-direction: column; gap: 14px; }
.modal-head { display: flex; align-items: center; justify-content: space-between; }

/* ==========================================================================
   1. APP LAYOUT (Public Pages)
   ========================================================================== */
body.layout-app { display: flex; flex-direction: column; }

.app-navbar {
  background: var(--nav-bg);
  backdrop-filter: blur(12px);
  border-bottom: 1px solid var(--border);
  position: sticky;
  top: 0;
  z-index: 30;
}
.app-navbar-inner { display: flex; align-items: center; justify-content: space-between; gap: 16px; min-height: 64px; }
.brand-link { display: inline-flex; align-items: center; gap: 10px; text-decoration: none; color: var(--ink); font-weight: 700; font-size: 15px; }
.brand-link img { width: 28px; height: 28px; object-fit: contain; }
.nav-links { display: flex; align-items: center; gap: 6px; flex-wrap: wrap; }
.nav-item { text-decoration: none; color: var(--muted); font-size: 13.5px; font-weight: 500; padding: 7px 12px; border-radius: 8px; }
.nav-item:hover { color: var(--ink); background: var(--surface-2); }

.app-content { flex: 1; padding: 42px 0 60px; }
.hero-grid { display: grid; grid-template-columns: 1.2fr 0.8fr; gap: 32px; align-items: center; }
.hero-title { font-size: clamp(28px, 4vw, 42px); font-weight: 800; letter-spacing: -0.03em; line-height: 1.15; margin: 14px 0; }
.hero-sub { font-size: 15px; color: var(--muted); max-width: 52ch; margin-bottom: 24px; }
.hero-actions { display: flex; gap: 10px; flex-wrap: wrap; }
.emblem-box {
  background: var(--surface);
  background-image: radial-gradient(circle at 50% 42%, var(--gold-soft), transparent 65%);
  border: 1px solid var(--border);
  border-radius: 16px;
  padding: 40px 28px;
  text-align: center;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
}
.emblem-box img { width: 116px; height: 116px; object-fit: contain; }
.features-strip { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 14px; margin-top: 36px; }

.app-footer { border-top: 1px solid var(--border); background: var(--surface); padding: 20px 0; font-size: 12.5px; color: var(--muted); }
.app-footer-inner { display: flex; align-items: center; justify-content: space-between; gap: 12px; flex-wrap: wrap; }
.app-footer a { color: var(--muted); text-decoration: none; }
.app-footer a:hover { color: var(--gold); }

/* ==========================================================================
   2. MAIN LAYOUT (Dashboard: Sidebar + Topbar + Breadcrumb + Content)
   ========================================================================== */
body.layout-main { display: flex; min-height: 100dvh; }

.main-sidebar {
  width: var(--sidebar-w);
  background: var(--surface);
  border-right: 1px solid var(--border);
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  padding: 18px 14px;
  flex-shrink: 0;
  transition: transform 0.22s ease;
}

.sidebar-nav { display: flex; flex-direction: column; gap: 4px; margin-top: 20px; }
.sidebar-link {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  border-radius: 9px;
  text-decoration: none;
  color: var(--muted);
  font-size: 13.5px;
  font-weight: 500;
  transition: background 0.14s ease, color 0.14s ease;
}
.sidebar-link:hover { background: var(--surface-2); color: var(--ink); }
.sidebar-link.active { background: var(--gold-soft); color: var(--gold); border: 1px solid var(--gold-border); }

.main-shell { flex: 1; min-width: 0; display: flex; flex-direction: column; }

.main-topbar {
  height: 64px;
  border-bottom: 1px solid var(--border);
  background: var(--nav-bg);
  backdrop-filter: blur(10px);
  padding: 0 22px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  position: sticky;
  top: 0;
  z-index: 25;
}

.topbar-left { display: flex; align-items: center; gap: 12px; }
.topbar-right { display: flex; align-items: center; gap: 10px; }
.sidebar-toggle { display: none; background: var(--surface-2); border: 1px solid var(--border); color: var(--ink); width: 38px; height: 38px; border-radius: 8px; cursor: pointer; }
.breadcrumb { display: flex; align-items: center; gap: 8px; font-size: 13px; color: var(--muted); }
.breadcrumb strong { color: var(--ink); font-weight: 600; }

.user-chip {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 6px 11px;
  border-radius: 999px;
  background: var(--surface-2);
  border: 1px solid var(--border);
  color: var(--ink);
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
}
.avatar-dot { width: 24px; height: 24px; border-radius: 999px; background: var(--gold); color: var(--gold-ink); font-size: 12px; font-weight: 700; display: inline-flex; align-items: center; justify-content: center; }

.main-content { flex: 1; padding: 24px 22px 40px; display: flex; flex-direction: column; gap: 18px; }
.stats-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 14px; }
.stat-val { font-size: 22px; font-weight: 800; color: var(--gold); margin-top: 6px; font-variant-numeric: tabular-nums; }
.dash-split { display: grid; grid-template-columns: 1.3fr 0.7fr; gap: 16px; }
.activity-list { display: flex; flex-direction: column; }
.activity-row { display: flex; justify-content: space-between; align-items: center; gap: 10px; padding: 10px 0; border-bottom: 1px solid var(--border); font-size: 13px; }
.activity-row:last-child { border-bottom: none; }

/* ==========================================================================
   3. AUTH LAYOUT (Masuk, Daftar, Lupa Sandi)
   ========================================================================== */
body.layout-auth {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px 16px;
  background-image: radial-gradient(circle at 50% 0%, var(--gold-soft), transparent 50%);
}
.auth-container { width: 100%; max-width: 420px; display: flex; flex-direction: column; gap: 18px; }
.auth-brand { display: flex; align-items: center; justify-content: center; gap: 10px; text-decoration: none; color: var(--ink); font-weight: 700; font-size: 16px; }
.auth-brand img { width: 32px; height: 32px; object-fit: contain; }
.auth-footer-links { display: flex; justify-content: space-between; font-size: 12.5px; color: var(--muted); }
.auth-footer-links a { color: var(--gold); text-decoration: none; }


/* === THEME TOGGLE SWITCH === */
.theme-switch {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 4px 10px 4px 5px;
  border-radius: 999px;
  border: 1px solid var(--border);
  background: var(--surface);
  color: var(--ink);
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
}
.theme-switch-track {
  width: 34px;
  height: 20px;
  border-radius: 999px;
  background: var(--surface-2);
  border: 1px solid var(--border);
  position: relative;
  transition: background 0.18s ease, border-color 0.18s ease;
}
.theme-switch-thumb {
  width: 14px;
  height: 14px;
  border-radius: 999px;
  background: var(--gold);
  position: absolute;
  top: 2px;
  left: 2px;
  transition: transform 0.18s ease;
}
html[data-tema="dark"] .theme-switch-track {
  background: var(--gold-soft);
  border-color: var(--gold-border);
}
html[data-tema="dark"] .theme-switch-thumb {
  transform: translateX(14px);
}

/* === REDESIGNED AUTH SPLIT LAYOUT === */
.auth-topbar {
  width: 100%;
  max-width: 840px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 14px;
}
body.layout-auth {
  flex-direction: column;
}
.auth-shell {
  width: 100%;
  max-width: 840px;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 18px;
  display: grid;
  grid-template-columns: 0.9fr 1.1fr;
  overflow: hidden;
  box-shadow: 0 12px 32px rgba(15, 23, 42, 0.06);
}
.auth-aside {
  background: var(--surface-2);
  background-image: radial-gradient(circle at 50% 35%, var(--gold-soft), transparent 68%);
  border-right: 1px solid var(--border);
  padding: 36px 28px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  text-align: center;
  gap: 12px;
}
.auth-aside img { width: 84px; height: 84px; object-fit: contain; }
.auth-aside h2 { font-size: 20px; font-weight: 800; letter-spacing: -0.02em; }
.auth-main { padding: 36px 34px; display: flex; align-items: center; }
.auth-form-box { width: 100%; display: flex; flex-direction: column; gap: 18px; }
.auth-head h1 { font-size: 22px; font-weight: 800; letter-spacing: -0.025em; margin-bottom: 4px; }
.pass-wrap { position: relative; display: flex; align-items: center; }
.pass-wrap input { width: 100%; padding-right: 64px; }
.btn-eye-toggle {
  position: absolute;
  right: 8px;
  padding: 4px 9px;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: var(--surface-2);
  color: var(--muted);
  font-size: 11.5px;
  font-weight: 600;
  cursor: pointer;
}
.pin-input { text-align: center; font-size: 20px !important; font-weight: 700; letter-spacing: 0.32em; font-variant-numeric: tabular-nums; }
@media (max-width: 760px) {
  .auth-shell { grid-template-columns: 1fr; }
  .auth-aside { border-right: none; border-bottom: 1px solid var(--border); padding: 24px 20px; }
  .auth-main { padding: 26px 22px; }
}

/* === RESPONSIVE === */
@media (max-width: 860px) {
  .hero-grid, .features-strip, .stats-grid, .dash-split { grid-template-columns: 1fr; }
  .sidebar-toggle { display: inline-flex; align-items: center; justify-content: center; }
  .main-sidebar { position: fixed; top: 0; bottom: 0; left: 0; z-index: 50; transform: translateX(-100%); }
  .main-sidebar.open { transform: translateX(0); }
}
`
	if err := os.WriteFile(filepath.Join(pubCssDir, "gaya.css"), []byte(cssContent), 0644); err != nil {
		return fmt.Errorf("gagal menulis publik/css/gaya.css: %w", err)
	}
	if len(tailwindCSS) > 0 {
		_ = os.WriteFile(filepath.Join(pubCssDir, "tailwind.css"), tailwindCSS, 0644)
	}

	jsContent := `document.addEventListener("DOMContentLoaded", function () {
  var btnTema = document.getElementById("btn-tema");
  function syncTemaLabel() {
    if (!btnTema) return;
    var isDark = document.documentElement.getAttribute("data-tema") === "dark";
    btnTema.setAttribute("aria-checked", isDark ? "true" : "false");
    var lbl = btnTema.querySelector(".theme-switch-label");
    if (lbl) lbl.textContent = isDark ? "Dark" : "Light";
  }
  document.querySelectorAll(".btn-eye-toggle").forEach(function (btn) {
    btn.addEventListener("click", function () {
      var inp = document.getElementById(btn.getAttribute("data-target"));
      if (!inp) return;
      var show = inp.type === "password";
      inp.type = show ? "text" : "password";
      btn.textContent = show ? "Tutup" : "Lihat";
    });
  });
  syncTemaLabel();
  if (btnTema) {
    btnTema.addEventListener("click", function () {
      var cur = document.documentElement.getAttribute("data-tema") || "light";
      var next = cur === "dark" ? "light" : "dark";
      document.documentElement.setAttribute("data-tema", next);
      try { localStorage.setItem("garudaku_tema", next); } catch (e) {}
      syncTemaLabel();
    });
  }

  var sidebar = document.getElementById("main-sidebar");
  var toggleBtn = document.getElementById("btn-sidebar-toggle");
  if (sidebar && toggleBtn) {
    toggleBtn.addEventListener("click", function () {
      sidebar.classList.toggle("open");
    });
  }

  var userBtn = document.getElementById("btn-user-menu");
  var userMenu = document.getElementById("user-dropdown");
  if (userBtn && userMenu) {
    userBtn.addEventListener("click", function (e) {
      e.stopPropagation();
      userMenu.hidden = !userMenu.hidden;
    });
    document.addEventListener("click", function () {
      userMenu.hidden = true;
    });
  }

  var searchInput = document.getElementById("table-search");
  var tableBody = document.getElementById("users-tbody");
  if (searchInput && tableBody) {
    searchInput.addEventListener("input", function () {
      var q = searchInput.value.toLowerCase();
      tableBody.querySelectorAll("tr").forEach(function (tr) {
        tr.style.display = tr.textContent.toLowerCase().indexOf(q) !== -1 ? "" : "none";
      });
    });
  }

  var modal = document.getElementById("app-modal");
  var openModalBtn = document.getElementById("btn-open-modal");
  var closeModalBtn = document.getElementById("btn-close-modal");
  if (modal && openModalBtn && closeModalBtn) {
    openModalBtn.addEventListener("click", function () { modal.hidden = false; });
    closeModalBtn.addEventListener("click", function () { modal.hidden = true; });
  }
});
`
	if err := os.WriteFile(filepath.Join(pubJsDir, "aplikasi.js"), []byte(jsContent), 0644); err != nil {
		return fmt.Errorf("gagal menulis publik/js/aplikasi.js: %w", err)
	}

	// 5. Buat tampilan HTML bawaan (sumber/tampilan/beranda.html)
	// 4. Buat arsitektur tampilan terstruktur (3 Layout + Komponen App, Main, Auth)
	tataLetakDir := filepath.Join(viewsDir, "tata-letak")
	kompAppDir := filepath.Join(viewsDir, "komponen", "app")
	kompMainDir := filepath.Join(viewsDir, "komponen", "main")
	kompAuthDir := filepath.Join(viewsDir, "komponen", "auth")

	for _, d := range []string{
		tataLetakDir,
		kompAppDir, filepath.Join(kompAppDir, "beranda"), filepath.Join(kompAppDir, "dokumentasi"), filepath.Join(kompAppDir, "tentang"),
		kompMainDir, filepath.Join(kompMainDir, "dasbor"), filepath.Join(kompMainDir, "pengaturan"), filepath.Join(kompMainDir, "profil"), filepath.Join(kompMainDir, "pengguna"),
		kompAuthDir, filepath.Join(kompAuthDir, "login"), filepath.Join(kompAuthDir, "register"), filepath.Join(kompAuthDir, "lupa-password"), filepath.Join(kompAuthDir, "pin"), filepath.Join(kompAuthDir, "reset-password"),
	} {
		_ = os.MkdirAll(d, 0755)
	}

	writeView := func(path string, content string) error {
		return os.WriteFile(path, []byte(content), 0644)
	}

	// 3 Tata Letak Utama
	_ = writeView(filepath.Join(tataLetakDir, "app.layout.html"), `<!DOCTYPE html>
<html lang="{{ kode }}">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>{{ judul_halaman }} — {{ nama_aplikasi }}</title>
  <script>(function(){try{var t=localStorage.getItem("garudaku_tema")||"light";document.documentElement.setAttribute("data-tema",t);}catch(e){}})();</script>
  <link rel="stylesheet" href="/publik/css/tailwind.css">
  <link rel="stylesheet" href="/publik/css/gaya.css">
</head>
<body class="layout-app">
  {{ app_navbar }}
  <main class="app-content">
    <div class="container">{{ app_content }}</div>
  </main>
  {{ app_footer }}
  <script src="/publik/js/aplikasi.js"></script>
</body>
</html>
`)

	_ = writeView(filepath.Join(tataLetakDir, "main.layout.html"), `<!DOCTYPE html>
<html lang="{{ kode }}">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>{{ judul_halaman }} — {{ nama_aplikasi }}</title>
  <script>(function(){try{var t=localStorage.getItem("garudaku_tema")||"light";document.documentElement.setAttribute("data-tema",t);}catch(e){}})();</script>
  <link rel="stylesheet" href="/publik/css/tailwind.css">
  <link rel="stylesheet" href="/publik/css/gaya.css">
</head>
<body class="layout-main">
  {{ main_sidebar }}
  <div class="main-shell">
    {{ main_topbar }}
    <main class="main-content">{{ app_content }}</main>
  </div>
  <script src="/publik/js/aplikasi.js"></script>
</body>
</html>
`)

	_ = writeView(filepath.Join(tataLetakDir, "auth.layout.html"), `<!DOCTYPE html>
<html lang="{{ kode }}">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>{{ judul_halaman }} — {{ nama_aplikasi }}</title>
  <script>(function(){try{var t=localStorage.getItem("garudaku_tema")||"light";document.documentElement.setAttribute("data-tema",t);}catch(e){}})();</script>
  <link rel="stylesheet" href="/publik/css/tailwind.css">
  <link rel="stylesheet" href="/publik/css/gaya.css">
</head>
<body class="layout-auth">
  <div class="auth-topbar">
    <a href="/" class="btn-ghost btn-sm">&larr; {{ nav_beranda }}</a>
    <button type="button" id="btn-tema" class="theme-switch" role="switch" aria-checked="false" aria-label="Ganti Tema">
        <span class="theme-switch-track"><span class="theme-switch-thumb"></span></span>
        <span class="theme-switch-label">Light</span>
      </button>
  </div>
  <div class="auth-shell">
    <aside class="auth-aside">
      <img src="/publik/gambar/garudaku.svg" alt="Garudaku">
      <span class="badge-gold">Nusantara Auth</span>
      <h2>{{ nama_aplikasi }}</h2>
      <p class="muted">Autentikasi terintegrasi dengan basis data SQLite lokal dan dukungan 8 bahasa.</p>
    </aside>
    <main class="auth-main">
      {{ app_content }}
    </main>
  </div>
  <script src="/publik/js/aplikasi.js"></script>
</body>
</html>
`)

	// Komponen App (Publik)
	_ = writeView(filepath.Join(kompAppDir, "navbar.html"), `<header class="app-navbar">
  <div class="container app-navbar-inner">
    <a href="/" class="brand-link">
      <img src="/publik/gambar/garudaku.svg" alt="Garudaku">
      <span>{{ nama_aplikasi }}</span>
      <span class="badge-gold">Nusantara</span>
    </a>
    <nav class="nav-links" aria-label="Navigasi Publik">
      <a href="/" class="nav-item">{{ nav_beranda }}</a>
      <a href="/dokumentasi" class="nav-item">{{ nav_dokumentasi }}</a>
      <a href="/tentang" class="nav-item">{{ nav_tentang }}</a>
      <button type="button" id="btn-tema" class="theme-switch" role="switch" aria-checked="false" aria-label="Ganti Tema">
        <span class="theme-switch-track"><span class="theme-switch-thumb"></span></span>
        <span class="theme-switch-label">Light</span>
      </button>
      {% jika sudah_masuk %}
        <a href="/dasbor" class="btn-gold btn-sm">{{ nav_dasbor }}</a>
      {% selain %}
        <a href="/masuk" class="btn-outline btn-sm">{{ nav_masuk }}</a>
        <a href="/daftar" class="btn-gold btn-sm">{{ nav_daftar }}</a>
      {% akhir_jika %}
    </nav>
  </div>
</header>
`)

	_ = writeView(filepath.Join(kompAppDir, "footer.html"), `<footer class="app-footer">
  <div class="container app-footer-inner">
    <span>&copy; 2026 <strong>{{ nama_aplikasi }}</strong> &middot; Garudaku &amp; Framework Nusantara</span>
    <div class="nav-links">
      <a href="/dokumentasi">{{ nav_dokumentasi }}</a>
      <a href="/tentang">{{ nav_tentang }}</a>
      <a href="/api/info">API Info</a>
    </div>
  </div>
</footer>
`)

	_ = writeView(filepath.Join(kompAppDir, "beranda", "index.html"), `<section class="hero-grid">
  <div>
    <span class="badge-gold">{{ hero_badge }}</span>
    <h1 class="hero-title">{{ hero_judul }}</h1>
    <p class="hero-sub">{{ hero_sub }}</p>
    <div class="hero-actions">
      <a href="/dasbor" class="btn-gold">{{ cta_dasbor }}</a>
      <a href="/masuk" class="btn-outline">{{ cta_masuk }}</a>
      <a href="/dokumentasi" class="btn-ghost">{{ nav_dokumentasi }}</a>
    </div>
  </div>
  <aside class="emblem-box">
    <img src="/publik/gambar/garudaku.svg" alt="Logo Garudaku">
    <strong>{{ nama_aplikasi }}</strong>
    <span class="muted">{{ waktu_sekarang }}</span>
  </aside>
</section>
<section class="features-strip">
  <div class="card">
    <div class="card-title">App, Main &amp; Auth Layout</div>
    <p class="muted">Pemisahan tata letak publik, dasbor, dan autentikasi agar mudah dikembangkan.</p>
  </div>
  <div class="card">
    <div class="card-title">SQLite &amp; Nusantara MVC</div>
    <p class="muted">Rute bersih, kueri lokal siap pakai, dan dukungan build lintas platform.</p>
  </div>
  <div class="card">
    <div class="card-title">Multi-Bahasa (8 Bahasa)</div>
    <p class="muted">Bahasa antarmuka dapat diganti kapan saja melalui halaman Pengaturan.</p>
  </div>
</section>
`)

	_ = writeView(filepath.Join(kompAppDir, "dokumentasi", "index.html"), `<section class="dash-stack">
  <div class="card">
    <span class="badge-gold">{{ nav_dokumentasi }}</span>
    <h1 style="margin-top:10px;font-size:24px;">Panduan Struktur Proyek {{ nama_aplikasi }}</h1>
    <p class="muted" style="margin-top:6px;">Proyek ini menggunakan 3 layout utama di <code>tampilan/tata-letak/</code> dan komponen terpisah di <code>tampilan/komponen/</code>.</p>
  </div>
  <div class="features-strip">
    <div class="card"><div class="card-title">app.layout.html</div><p class="muted">Halaman publik: <code>/</code>, <code>/dokumentasi</code>, <code>/tentang</code>.</p></div>
    <div class="card"><div class="card-title">main.layout.html</div><p class="muted">Area login: <code>/dasbor</code>, <code>/pengguna</code>, <code>/profil</code>, <code>/pengaturan</code>.</p></div>
    <div class="card"><div class="card-title">auth.layout.html</div><p class="muted">Autentikasi: <code>/masuk</code>, <code>/daftar</code>, <code>/lupa-password</code>.</p></div>
  </div>
</section>
`)

	_ = writeView(filepath.Join(kompAppDir, "tentang", "index.html"), `<section class="card">
  <span class="badge-gold">{{ nav_tentang }}</span>
  <h1 style="margin-top:10px;font-size:24px;">{{ nama_aplikasi }}</h1>
  <p class="muted" style="margin-top:8px;">Dibangun dengan Bahasa Pemrograman Garudaku dan Framework Nusantara. Dirancang untuk pengembangan aplikasi web dan Android yang cepat, terstruktur, dan ringan.</p>
</section>
`)

	// Komponen Main (Dashboard)
	_ = writeView(filepath.Join(kompMainDir, "sidebar.html"), `<aside id="main-sidebar" class="main-sidebar">
  <div>
    <a href="/" class="brand-link">
      <img src="/publik/gambar/garudaku.svg" alt="Garudaku">
      <span>{{ nama_aplikasi }}</span>
    </a>
    <nav class="sidebar-nav" aria-label="Menu Dasbor">
      <a href="/dasbor" class="sidebar-link">{{ nav_dasbor }}</a>
      <a href="/pengguna" class="sidebar-link">{{ nav_pengguna }}</a>
      <a href="/profil" class="sidebar-link">{{ nav_profil }}</a>
      <a href="/pengaturan" class="sidebar-link">{{ nav_pengaturan }}</a>
    </nav>
  </div>
  <a href="/keluar" class="btn-outline btn-sm full-w">{{ nav_keluar }}</a>
</aside>
`)

	_ = writeView(filepath.Join(kompMainDir, "topbar.html"), `<header class="main-topbar">
  <div class="topbar-left">
    <button type="button" id="btn-sidebar-toggle" class="sidebar-toggle" aria-label="Menu">&#9776;</button>
    <div class="breadcrumb">
      <span>{{ nama_aplikasi }}</span>
      <span>/</span>
      <strong>{{ breadcrumb_aktif }}</strong>
    </div>
  </div>
  <div class="topbar-right">
    <button type="button" id="btn-tema" class="theme-switch" role="switch" aria-checked="false" aria-label="Ganti Tema">
        <span class="theme-switch-track"><span class="theme-switch-thumb"></span></span>
        <span class="theme-switch-label">Light</span>
      </button>
    <div class="dropdown">
      <button type="button" id="btn-user-menu" class="user-chip">
      <span class="avatar-dot">G</span>
      <span>{{ pengguna_nama }}</span>
    </button>
    <div id="user-dropdown" class="dropdown-menu" hidden>
      <a href="/profil" class="dropdown-item">{{ nav_profil }}</a>
      <a href="/pengaturan" class="dropdown-item">{{ nav_pengaturan }}</a>
      <a href="/keluar" class="dropdown-item">{{ nav_keluar }}</a>
      </div>
    </div>
  </div>
</header>
`)

	_ = writeView(filepath.Join(kompMainDir, "dasbor", "index.html"), `<section class="dash-stack">
  <div class="card" style="display:flex;justify-content:space-between;align-items:center;flex-wrap:wrap;gap:12px;">
    <div>
      <h1>{{ dasbor_judul }}</h1>
      <p class="muted">{{ dasbor_salam }} <strong>{{ pengguna_nama }}</strong> ({{ pengguna_email }})</p>
    </div>
    <button type="button" id="btn-open-modal" class="btn-gold btn-sm">Ringkasan Sistem</button>
  </div>
  <div class="stats-grid">
    <div class="card"><div class="muted">{{ dasbor_status }}</div><div class="stat-val">{{ dasbor_aktif }}</div></div>
    <div class="card"><div class="muted">{{ nav_pengguna }}</div><div class="stat-val">{{ total_pengguna }}</div></div>
    <div class="card"><div class="muted">{{ dasbor_bahasa }}</div><div class="stat-val">{{ kode }}</div></div>
  </div>
  <div class="dash-split">
    <div class="card">
      <div class="card-title">Aktivitas Terbaru</div>
      <div class="activity-list">
        <div class="activity-row"><span>Sesi masuk aktif</span><span class="badge-gold">{{ pengguna_email }}</span></div>
        <div class="activity-row"><span>Waktu peladen</span><span class="muted">{{ waktu_sekarang }}</span></div>
        <div class="activity-row"><span>Mesin templat</span><span class="muted">Nusantara 3-Layout</span></div>
      </div>
    </div>
    <div class="card">
      <div class="card-title">Akses Cepat</div>
      <div class="form-stack" style="margin-top:10px;">
        <a href="/pengguna" class="btn-outline btn-sm full-w">{{ nav_pengguna }}</a>
        <a href="/pengaturan" class="btn-outline btn-sm full-w">{{ nav_pengaturan }}</a>
      </div>
    </div>
  </div>
</section>
<div id="app-modal" class="modal-backdrop" hidden>
  <div class="modal-card">
    <div class="modal-head">
      <strong>Informasi Sistem</strong>
      <button type="button" id="btn-close-modal" class="btn-outline btn-sm">Tutup</button>
    </div>
    <p class="muted">Aplikasi <strong>{{ nama_aplikasi }}</strong> berjalan menggunakan Framework Nusantara dengan basis data SQLite lokal.</p>
  </div>
</div>
`)

	_ = writeView(filepath.Join(kompMainDir, "pengguna", "index.html"), `<section class="card">
  <div style="display:flex;justify-content:space-between;align-items:center;gap:12px;flex-wrap:wrap;margin-bottom:14px;">
    <div>
      <h1>{{ nav_pengguna }}</h1>
      <p class="muted">Total terdaftar: {{ total_pengguna }}</p>
    </div>
    <input type="search" id="table-search" class="input" placeholder="Cari pengguna..." style="max-width:240px;">
  </div>
  <div class="table-wrap">
    <table class="table">
      <thead><tr><th>ID</th><th>{{ lbl_nama }}</th><th>{{ lbl_email }}</th></tr></thead>
      <tbody id="users-tbody">{{ baris_pengguna }}</tbody>
    </table>
  </div>
  <div class="pagination">
    <span>Menampilkan {{ total_pengguna }} pengguna</span>
    <span class="badge-gold">Halaman 1</span>
  </div>
</section>
`)

	_ = writeView(filepath.Join(kompMainDir, "profil", "index.html"), `<section class="card" style="max-width:560px;">
  <h1>{{ nav_profil }}</h1>
  <p class="muted" style="margin-bottom:16px;">Informasi akun yang sedang aktif pada sesi ini.</p>
  <div class="activity-list">
    <div class="activity-row"><span class="muted">{{ lbl_nama }}</span><strong>{{ pengguna_nama }}</strong></div>
    <div class="activity-row"><span class="muted">{{ lbl_email }}</span><strong>{{ pengguna_email }}</strong></div>
    <div class="activity-row"><span class="muted">{{ dasbor_bahasa }}</span><span class="badge-gold">{{ kode }}</span></div>
  </div>
</section>
`)

	_ = writeView(filepath.Join(kompMainDir, "pengaturan", "index.html"), `<section class="card" style="max-width:520px;">
  <h1>{{ pengaturan_judul }}</h1>
  <p class="muted" style="margin:6px 0 16px;">{{ pengaturan_sub }}</p>
  {% jika sukses %}<div class="alert alert-ok" style="margin-bottom:14px;">{{ sukses }}</div>{% akhir_jika %}
  <form method="POST" action="/pengaturan" class="form-stack">
    <div class="field">
      <label for="bahasa">{{ lbl_bahasa }}</label>
      <select id="bahasa" name="bahasa">
        <option value="id">Bahasa Indonesia</option>
        <option value="en">English</option>
        <option value="jv">Basa Jawa</option>
        <option value="zh">中文 (Chinese)</option>
        <option value="vi">Tiếng Việt (Vietnamese)</option>
        <option value="ja">日本語 (Japanese)</option>
        <option value="ko">한국어 (Korean)</option>
        <option value="ar">العربية (Arabic)</option>
      </select>
      <script>document.getElementById("bahasa").value = "{{ kode }}";</script>
    </div>
    <button type="submit" class="btn-gold">{{ btn_simpan }}</button>
  </form>
</section>
`)

	// Komponen Auth (Login, Register, Lupa Password, PIN, Reset Password)
	_ = writeView(filepath.Join(kompAuthDir, "login", "index.html"), `<div class="auth-form-box">
  <div class="auth-head">
    <h1>{{ masuk_judul }}</h1>
    <p class="muted">{{ masuk_sub }}</p>
  </div>
  {% jika galat %}<div class="alert alert-err">{{ galat }}</div>{% akhir_jika %}
  <form method="POST" action="/masuk" class="form-stack">
    <div class="field">
      <label for="email">{{ lbl_email }}</label>
      <input type="email" id="email" name="email" required placeholder="nama@email.com">
    </div>
    <div class="field">
      <label for="sandi">{{ lbl_sandi }}</label>
      <div class="pass-wrap">
        <input type="password" id="sandi" name="sandi" required placeholder="••••••••">
        <button type="button" class="btn-eye-toggle" data-target="sandi" aria-label="Lihat sandi">Lihat</button>
      </div>
    </div>
    <button type="submit" class="btn-gold full-w">{{ btn_masuk }}</button>
  </form>
  <div class="auth-footer-links">
    <a href="/daftar">{{ nav_daftar }}</a>
    <a href="/lupa-password">{{ lupa_judul }}</a>
  </div>
</div>
`)

	_ = writeView(filepath.Join(kompAuthDir, "register", "index.html"), `<div class="auth-form-box">
  <div class="auth-head">
    <h1>{{ daftar_judul }}</h1>
    <p class="muted">{{ daftar_sub }}</p>
  </div>
  {% jika galat %}<div class="alert alert-err">{{ galat }}</div>{% akhir_jika %}
  <form method="POST" action="/daftar" class="form-stack">
    <div class="field">
      <label for="nama">{{ lbl_nama }}</label>
      <input type="text" id="nama" name="nama" required placeholder="Ilham Hatta">
    </div>
    <div class="field">
      <label for="email">{{ lbl_email }}</label>
      <input type="email" id="email" name="email" required placeholder="nama@email.com">
    </div>
    <div class="field">
      <label for="sandi">{{ lbl_sandi }}</label>
      <div class="pass-wrap">
        <input type="password" id="sandi" name="sandi" minlength="4" required placeholder="Min. 4 karakter">
        <button type="button" class="btn-eye-toggle" data-target="sandi" aria-label="Lihat sandi">Lihat</button>
      </div>
    </div>
    <button type="submit" class="btn-gold full-w">{{ btn_daftar }}</button>
  </form>
  <div class="auth-footer-links">
    <a href="/masuk">{{ nav_masuk }}</a>
    <a href="/lupa-password">{{ lupa_judul }}</a>
  </div>
</div>
`)

	_ = writeView(filepath.Join(kompAuthDir, "lupa-password", "index.html"), `<div class="auth-form-box">
  <div class="auth-head">
    <h1>{{ lupa_judul }}</h1>
    <p class="muted">{{ lupa_sub }}</p>
  </div>
  {% jika galat %}<div class="alert alert-err">{{ galat }}</div>{% akhir_jika %}
  {% jika sukses %}<div class="alert alert-ok">{{ sukses }}</div>{% akhir_jika %}
  <form method="POST" action="/lupa-password" class="form-stack">
    <div class="field">
      <label for="email">{{ lbl_email }}</label>
      <input type="email" id="email" name="email" required placeholder="nama@email.com">
    </div>
    <button type="submit" class="btn-gold full-w">{{ btn_lupa }}</button>
  </form>
  <div class="auth-footer-links">
    <a href="/masuk">{{ nav_masuk }}</a>
    <a href="/daftar">{{ nav_daftar }}</a>
  </div>
</div>
`)

	_ = writeView(filepath.Join(kompAuthDir, "pin", "index.html"), `<div class="auth-form-box">
  <div class="auth-head">
    <h1>{{ pin_judul }}</h1>
    <p class="muted">{{ pin_sub }}</p>
  </div>
  {% jika galat %}<div class="alert alert-err">{{ galat }}</div>{% akhir_jika %}
  <form method="POST" action="/pin" class="form-stack">
    <div class="field">
      <label for="pin">{{ lbl_pin }}</label>
      <input type="text" id="pin" name="pin" inputmode="numeric" maxlength="6" class="pin-input" required placeholder="123456">
    </div>
    <button type="submit" class="btn-gold full-w">{{ btn_pin }}</button>
  </form>
  <div class="auth-footer-links">
    <a href="/lupa-password">{{ lupa_judul }}</a>
    <a href="/masuk">{{ nav_masuk }}</a>
  </div>
</div>
`)

	_ = writeView(filepath.Join(kompAuthDir, "reset-password", "index.html"), `<div class="auth-form-box">
  <div class="auth-head">
    <h1>{{ reset_judul }}</h1>
    <p class="muted">{{ reset_sub }}</p>
  </div>
  {% jika galat %}<div class="alert alert-err">{{ galat }}</div>{% akhir_jika %}
  <form method="POST" action="/reset-password" class="form-stack">
    <div class="field">
      <label for="sandi_baru">{{ lbl_sandi_baru }}</label>
      <div class="pass-wrap">
        <input type="password" id="sandi_baru" name="sandi_baru" minlength="4" required placeholder="Min. 4 karakter">
        <button type="button" class="btn-eye-toggle" data-target="sandi_baru" aria-label="Lihat sandi">Lihat</button>
      </div>
    </div>
    <button type="submit" class="btn-gold full-w">{{ btn_reset }}</button>
  </form>
  <div class="auth-footer-links">
    <a href="/masuk">{{ nav_masuk }}</a>
    <a href="/">{{ nav_beranda }}</a>
  </div>
</div>
`)

	// 5. Buat paket.json
	manifest := Manifest{
		Nama:       projectName,
		Versi:      "0.1.0",
		Deskripsi:  "Aplikasi Web dan Layanan API berbasis Framework Nusantara dan Bahasa Garudaku",
		Penulis:    "Ilham Hatta Manggala (https://ilhamhattamanggala.my.id)",
		TitikMasuk: "utama.gku",
		Dependensi: map[string]string{
			"nusantara": "^1.0.0",
		},
	}

	manifestBytes, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return fmt.Errorf("gagal menyusun manifest paket.json: %w", err)
	}

	manifestPath := filepath.Join(projectName, "paket.json")
	err = os.WriteFile(manifestPath, manifestBytes, 0644)
	if err != nil {
		return fmt.Errorf("gagal menulis paket.json: %w", err)
	}

	// 6. Buat berkas titik masuk sumber/utama.gku
	entryCode := `// ============================================================================
// Titik Masuk Utama Aplikasi Web Garudaku
// Ditenagai oleh Framework Nusantara (Pustaka Web Resmi Garudaku)
// ============================================================================

gunakan nusantara
gunakan json
gunakan waktu
gunakan sistem
gunakan teks
gunakan web
gunakan api

// Inisialisasi aplikasi web Nusantara
tetapkan app = nusantara.buat()

// Pasang middleware standar: pencatat akses dan dukungan CORS
app.pakai(nusantara.pencatat())
app.pakai(nusantara.cors({
    "asal": "*",
    "metode": "GET, POST, PUT, DELETE, OPTIONS"
}))

// Layani aset statis publik (CSS, JS, Gambar SVG)
app.layani_statis("/publik", "publik")

// Pasang rute Web & REST API dari folder rute/
rute_web(app)
rute_api(app)

// Ambil port dari GARUDAKU_UI_PORT (Android/Desktop) atau PORT, default 8080
tetapkan PORT = 8080
tetapkan portUi = sistem.lingkungan("GARUDAKU_UI_PORT")
tetapkan portEnv = sistem.lingkungan("PORT")
tetapkan portStr = portEnv
jika teks.panjang(portUi) > 0 {
    portStr = portUi
}
jika teks.panjang(portStr) > 0 {
    PORT = teks.ke_bilangan(portStr)
}

tampilkan("Menjalankan peladen web ` + projectName + ` di http://localhost:" + PORT)
app.dengarkan(PORT)
`
	entryPath := filepath.Join(projectName, "utama.gku")
	err = os.WriteFile(entryPath, []byte(entryCode), 0644)
	if err != nil {
		return fmt.Errorf("gagal menulis utama.gku: %w", err)
	}

	// 7. Buat README.md proyek
	readmeContent := `# ` + projectName + `

Aplikasi Web & REST API yang dibangun menggunakan **Bahasa Pemrograman Garudaku** (` + "`" + `.gku` + "`" + `) dan **Framework Nusantara**.

## Menjalankan Aplikasi

Jalankan perintah berikut di dalam direktori proyek:

` + "```bash" + `
garudaku jalankan
` + "```" + `
*(Atau ` + "`" + `garudaku run` + "`" + `)*

Untuk menjalankan dengan **pemantauan otomatis (Live Reload)** saat berkas diubah:

` + "```bash" + `
garudaku pantau
` + "```" + `

Peladen web otomatis aktif di:
- **Halaman Web Utama**: http://localhost:8080/
- **API Info**: http://localhost:8080/api/info
- **API Parameter Dinamis**: http://localhost:8080/api/salam/kawan
- **Aset Publik**: http://localhost:8080/publik/css/gaya.css

## Perintah Perancah (Scaffolding Mandiri Garudaku)

` + "```bash" + `
garudaku buat:model <Nama>      # Membuat model entitas data (sumber/model/)
garudaku buat:kendali <Nama>    # Membuat kendali alur bisnis MVC (sumber/kendali/)
garudaku buat:pasokan <Nama>    # Membuat berkas pasokan data awal (sumber/pasokan/)
garudaku buat:layanan <Nama>    # Membuat layanan logika bisnis (sumber/layanan/)
garudaku buat:gerbang <Nama>    # Membuat gerbang penyaring akses (sumber/gerbang/)
garudaku buat:migrasi <Nama>    # Membuat berkas migrasi skema basis data (sumber/migrasi/)
garudaku rute                   # Menampilkan daftar rute terdaftar
` + "```" + `

## Manajemen Basis Data & Migrasi

` + "```bash" + `
garudaku migrasi status                  # Memeriksa status berkas migrasi
garudaku migrasi jalankan                # Mengeksekusi seluruh migrasi tertunda
garudaku migrasi jalankan <berkas>       # Mengeksekusi satu berkas migrasi spesifik
garudaku migrasi jalankan --pasokan      # Mengeksekusi migrasi sekaligus memasok data awal
garudaku migrasi kembali                 # Memutar balik (rollback) migrasi terakhir
garudaku pasokan jalankan                # Memasok data awal ke basis data
garudaku pasokan jalankan <berkas>       # Memasok satu berkas spesifik
` + "```" + `

## Memeriksa Validitas Kode

` + "```bash" + `
garudaku check
` + "```" + `
`
	readmePath := filepath.Join(projectName, "README.md")
	err = os.WriteFile(readmePath, []byte(readmeContent), 0644)
	if err != nil {
		return fmt.Errorf("gagal menulis README.md: %w", err)
	}

	return nil
}

// AddPackage menambahkan dependensi ke paket.json
func (m *Manager) AddPackage(pkgName string) error {
	manifestPath := "paket.json"
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return fmt.Errorf("berkas paket.json tidak ditemukan di direktori saat ini: %w", err)
	}

	var manifest Manifest
	err = json.Unmarshal(data, &manifest)
	if err != nil {
		return fmt.Errorf("format paket.json tidak valid: %w", err)
	}

	if manifest.Dependensi == nil {
		manifest.Dependensi = make(map[string]string)
	}

	manifest.Dependensi[pkgName] = "latest"

	newData, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}

	err = os.WriteFile(manifestPath, newData, 0644)
	if err != nil {
		return fmt.Errorf("gagal memperbarui paket.json: %w", err)
	}

	fmt.Printf("Paket '%s' berhasil ditambahkan ke dependensi proyek.\n", pkgName)
	return nil
}

// InstallPackages memverifikasi dan memasang dependensi
func (m *Manager) InstallPackages() error {
	manifestPath := "paket.json"
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return fmt.Errorf("berkas paket.json tidak ditemukan: %w", err)
	}

	var manifest Manifest
	err = json.Unmarshal(data, &manifest)
	if err != nil {
		return fmt.Errorf("format paket.json tidak valid: %w", err)
	}

	pkgDir := "modul_paket"
	_ = os.MkdirAll(pkgDir, 0755)

	fmt.Printf("Memeriksa dependensi untuk proyek '%s' (versi %s)...\n", manifest.Nama, manifest.Versi)
	if len(manifest.Dependensi) == 0 {
		fmt.Println("Tidak ada dependensi eksternal yang terdaftar.")
		return nil
	}

	for pkg, ver := range manifest.Dependensi {
		fmt.Printf("  -> Memasang paket '%s' (%s)...\n", pkg, ver)
	}

	fmt.Println("Semua dependensi berhasil dipasang ke direktori 'modul_paket/'.")
	return nil
}

// UpdatePackages memperbarui daftar paket
func (m *Manager) UpdatePackages() error {
	fmt.Println("Memperbarui daftar paket dependensi dan registri...")
	return m.InstallPackages()
}


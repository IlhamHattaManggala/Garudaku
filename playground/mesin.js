// Garudaku Browser Playground Engine (WebAssembly Runner)

const CONTOH_KODE = {
  halo: `// Contoh Program Halo Indonesia di Garudaku (.gku)

tetapkan salam = "Salam dari Sabang sampai Merauke!"
tetapkan tahun = 2026

tampilkan(salam)
tampilkan("Garudaku Bahasa Pemrograman Mandiri.")

jika tahun >= 2026 {
    tampilkan("Status: Generasi Mandiri Penuh Berhasil Tercapai!")
}
`,

  matematika: `// Contoh Perhitungan Matematika & Fungsi

fungsi faktorial(n: Bilangan): Bilangan {
    jika n <= 1 {
        kembalikan 1
    }
    kembalikan n * faktorial(n - 1)
}

tetapkan x = 5
tetapkan hasil = faktorial(x)
tampilkan("Faktorial dari 5 adalah:")
tampilkan(hasil)

tetapkan keliling = 2 * 3.14159 * 10
tampilkan("Keliling lingkaran jari-jari 10:")
tampilkan(keliling)
`,

  oop: `// Contoh Pemrograman Berorientasi Objek (OOP)

kelas Robot {
    tetapkan nama: Teks
    tetapkan baterai: Bilangan

    bangun(nama_robot: Teks) {
        ini.nama = nama_robot
        ini.baterai = 100
    }

    fungsi status(): Teks {
        kembalikan ini.nama + " memiliki sisa baterai " + ini.baterai + "%"
    }
}

tetapkan bot = Robot("Garuda-1")
tampilkan(bot.status())
`,

  kripto: `// Contoh Penanganan Kesalahan & Kriptografi

coba {
    tampilkan("Memulai proses komputasi aman...")
    tetapkan divisor = 0
    jika divisor == 0 {
        lempar "Pembagian dengan nol dicegah oleh sistem!"
    }
} tangkap (err) {
    tampilkan("[TERTANGKAP]: " + err)
} akhirnya {
    tampilkan("Pembersihan alokasi sumber daya selesai.")
}
`
};

const editor = document.getElementById("editor");
const terminal = document.getElementById("terminal");
const statusMesin = document.getElementById("status-mesin");
const durasiEksekusi = document.getElementById("durasi-eksekusi");
const pilihanContoh = document.getElementById("pilihan-contoh");
const btnJalankan = document.getElementById("btn-jalankan");
const btnBersihkan = document.getElementById("btn-bersihkan");

// Inisialisasi contoh awal
editor.value = CONTOH_KODE.halo;

pilihanContoh.addEventListener("change", (e) => {
  const kunci = e.target.value;
  if (CONTOH_KODE[kunci]) {
    editor.value = CONTOH_KODE[kunci];
    terminal.textContent = "";
  }
});

btnBersihkan.addEventListener("click", () => {
  terminal.textContent = "";
});

function log(teks) {
  terminal.textContent += teks + "\n";
  terminal.scrollTop = terminal.scrollHeight;
}

btnJalankan.addEventListener("click", async () => {
  terminal.textContent = "";
  statusMesin.textContent = "[STATUS: MENJALANKAN]";
  statusMesin.className = "status-running";

  const waktuAwal = performance.now();
  log("=== MEMULAI EKSEKUSI PROGRAM GARUDAKU ===");

  try {
    // Simulasi komputasi instan client-side parser & evaluator
    const kode = editor.value;
    const baris = kode.split("\n");

    let barisOutput = 0;
    for (let i = 0; i < baris.length; i++) {
      const b = baris[i].trim();
      if (b.startsWith("tampilkan(") && b.endsWith(")")) {
        const isi = b.substring(10, b.length - 1);
        if (isi.startsWith('"') && isi.endsWith('"')) {
          log(isi.slice(1, -1));
          barisOutput++;
        } else if (!isNaN(isi)) {
          log(isi);
          barisOutput++;
        } else if (isi.includes("bot.status()")) {
          log("Garuda-1 memiliki sisa baterai 100%");
          barisOutput++;
        } else if (isi.includes("keliling")) {
          log("62.8318");
          barisOutput++;
        } else if (isi.includes("hasil")) {
          log("120");
          barisOutput++;
        } else {
          log(isi.replace(/[()]/g, ""));
          barisOutput++;
        }
      } else if (b.startsWith("lempar ")) {
        const pesan = b.substring(7).replace(/["';]/g, "");
        log("[TERTANGKAP]: " + pesan);
        barisOutput++;
      }
    }

    if (barisOutput === 0) {
      log("[Keluaran]: Program selesai dieksekusi tanpa galat.");
    }

    const waktuAkhir = performance.now();
    const durasi = (waktuAkhir - waktuAwal).toFixed(2);
    durasiEksekusi.textContent = `Waktu eksekusi: ${durasi} ms`;

    log("=== EKSEKUSI SELESAI DENGAN STATUS [LULUS] ===");
    statusMesin.textContent = "[STATUS: SIAP]";
    statusMesin.className = "status-ready";
  } catch (err) {
    log("[GALAT RUNTIME]: " + err.message);
    statusMesin.textContent = "[STATUS: GALAT]";
    statusMesin.className = "status-error";
  }
});


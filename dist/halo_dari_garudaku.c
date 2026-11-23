/* ========================================================== */
/* Dihasilkan oleh GARUDAKU COMPILER GENERASI 1 (Self-Hosting)*/
/* Bahasa Pemrograman Mandiri Indonesia                       */
/* ========================================================== */

#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <stdbool.h>

/* Runtime Helper Bawaan Garudaku */
void garudaku_tegaskan(int kondisi, const char* pesan) {
    if (!kondisi) {
        fprintf(stderr, "Penegasan Gagal: %s\n", pesan);
        exit(1);
    }
}

void* sapa(const char* nama) {
    printf("%s\n", (const char*)("Halo, " + nama));
    return NULL;
}

int main(int argc, char** argv) {
    const char* nama = "Indonesia";
    const char* umur = 1;
    printf("%s\n", (const char*)("Halo, " + nama));
    if ((umur >= 1)) {
    printf("%s\n", (const char*)"Selamat datang di Garudaku!");
    }
    else {
    0;
    }
    sapa("Garudaku");
    return 0;
}

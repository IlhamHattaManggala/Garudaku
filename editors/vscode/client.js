// Garudaku VS Code Extension Entry Point
// Menghubungkan antarmuka VS Code dengan daemon Language Server Protocol (garudaku lsp)

const vscode = require('vscode');
const { spawn } = require('child_process');

let lspProcess = null;

function activate(context) {
    console.log('[Garudaku] Ekstensi Garudaku aktif.');

    // 1. Daftarkan Perintah Jalankan Berkas (.gku)
    let runCmd = vscode.commands.registerCommand('garudaku.run', function () {
        const editor = vscode.window.activeTextEditor;
        if (!editor) {
            vscode.window.showInformationMessage('Tidak ada berkas Garudaku yang sedang dibuka.');
            return;
        }
        const filePath = editor.document.fileName;
        const terminal = vscode.window.createTerminal(`Garudaku: ${editor.document.fileName}`);
        terminal.show();
        terminal.sendText(`garudaku run "${filePath}"`);
    });

    // 2. Daftarkan Perintah Periksa Sintaks & Semantik (.gku)
    let checkCmd = vscode.commands.registerCommand('garudaku.check', function () {
        const editor = vscode.window.activeTextEditor;
        if (!editor) return;
        const filePath = editor.document.fileName;
        const terminal = vscode.window.createTerminal('Garudaku Check');
        terminal.show();
        terminal.sendText(`garudaku check "${filePath}"`);
    });

    // 3. Daftarkan Perintah Format Berkas
    let fmtCmd = vscode.commands.registerCommand('garudaku.format', function () {
        const editor = vscode.window.activeTextEditor;
        if (!editor) return;
        const filePath = editor.document.fileName;
        const terminal = vscode.window.createTerminal('Garudaku Format');
        terminal.show();
        terminal.sendText(`garudaku fmt "${filePath}" -w`);
    });

    // 4. Daftarkan Provider Formatting Dokumen
    let formatProvider = vscode.languages.registerDocumentFormattingEditProvider('garudaku', {
        provideDocumentFormattingEdits(document) {
            return [];
        }
    });

    context.subscriptions.push(runCmd, checkCmd, fmtCmd, formatProvider);
}

function deactivate() {
    if (lspProcess) {
        lspProcess.kill();
        lspProcess = null;
    }
}

module.exports = {
    activate,
    deactivate
};


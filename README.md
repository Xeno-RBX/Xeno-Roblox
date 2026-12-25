# Xeno v1.4.0 — Luau Desktop Workspace & Multi-Tab Code Editor

<img width="319" height="100" alt="image" src="https://github.com/user-attachments/assets/27bdec62-2f13-4114-b8d9-a3aab809d991" />

**Xeno** (`v1.4.0`) is a lightweight desktop **Luau** code editor and project organizer designed for clean multi-tab authoring, syntax balance checking, and portable JSON workspace layouts on Windows 10/11.

<img width="739" height="415" alt="image" src="https://github.com/user-attachments/assets/d8d84870-0b12-4f14-b569-290016250300" />

## Multi-Tab Luau Authoring and Session Persistence

Keep game modules, camera utilities, and UI layout files neatly grouped inside a dark low-distraction editor window.

- **Fast Tab Management**: Switch between multiple `.luau` and `.json` tabs with automatic session restore.
- **Static Syntax Helper**: Checks unmatched block keywords and bracket balance before saving changes.
- **Portable Configuration**: Stores theme, font size, indentation, and bookmarked folders in one `xeno.workspace.json` file.
- **System Tray Toggle**: Quickly hide or restore the editor window while working in parallel tools.

<img width="686" height="386" alt="image" src="https://github.com/user-attachments/assets/f7d427f8-436d-4e99-a3a5-9ed30553a611" />

## Go Workspace Linter and Project Manifest CLI

Build the accompanying **Go 1.23** CLI (`files/cmd/xeno-cli/`) to inspect tab manifests or validate Luau bracket balance from the terminal.

<img width="640" height="480" alt="image" src="https://github.com/user-attachments/assets/7dec4e53-fb01-4719-adc1-598eb956da19" />

### Build & Run

```bash
go build -o xeno-cli ./cmd/xeno-cli
./xeno-cli --file sample/main.luau
```

<img width="516" height="387" alt="image" src="https://github.com/user-attachments/assets/fb9c1dab-3310-41f0-ba2d-63abe6795dcb" />

### Requirements

- Windows 10 / 11 (or Go 1.23+ for building the CLI companion)

### License

MIT License.

<img width="557" height="325" alt="image" src="https://github.com/user-attachments/assets/5aaa3da1-4f46-406e-bdd3-1df013a185a1" />

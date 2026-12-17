# G502 Hero → Xbox One Controller Interface (Go / Linux)

A pure-Go Linux desktop application that turns a **Logitech G502 Hero** gaming mouse into a genuine virtual **Microsoft Xbox One S Controller** (`/dev/uinput`) — recognized natively by Steam, Proton, SDL2/SDL3, RetroArch, Wine, and Linux games.

Zero CGO and zero external Go dependencies: builds into a single self-contained binary with an embedded interactive desktop web interface.

## Features

- **Native Linux Virtual Xbox One Gamepad (`/dev/uinput`)**: Emulates `Microsoft X-Box One S pad` (`045e:02ea`) with all face buttons (`A/B/X/Y`), bumpers (`LB/RB`), 10-bit triggers (`LT/RT`, `0–1023`), D-Pad (`ABS_HAT0X/Y`), menu buttons (`View/Menu/Guide`), stick clicks (`LS/RS`), and both analog sticks (`ABS_X/Y`, `ABS_RX/RY`).
- **Interactive Desktop Interface**:
  - Live SVG hardware visualizers for both the **Logitech G502 Hero** and **Xbox One Controller**.
  - **Capture / Learn Button Mode**: Click *Capture G502 Button* and press any physical mouse button, 4-way scroll wheel direction, or onboard keyboard key.
  - **Two-Layer Remapping (Base + Shift Layer)**: Hold a single modifier button (e.g. G4 Thumb Back or Sniper) to double your buttons and switch the optical sensor between Left Stick and Right Stick — covering 100% of an Xbox controller with zero stuck buttons on layer transitions.
  - **Optical Sensor → Analog Stick**: Supports both **Velocity (Spring-Return)** mode for camera/aiming and **Deflection (Virtual Stick)** mode for steering/movement, with sensitivity, decay, deadzone, and axis inversion controls.
  - **Hold & Toggle Modes**: Latch any button (e.g. sprint/aim/crouch) with Toggle mode.
  - **Multi-Device G502 Support**: Automatically detects both the G502 mouse node and its companion keyboard node (for buttons bound to keys in onboard memory / Piper).
  - **Safe Exclusive Mouse Grab (`EVIOCGRAB`)**: Prevents clicks from hitting desktop windows while gaming, with a built-in **Emergency Ungrab Chord** (hold **Left + Right + Middle Click** for 1.5s).
  - **Profiles**: Includes 3 G502 presets (*Balanced*, *FPS / Shooter*, *Platformer / Racing*), JSON persistence (`~/.config/g502-xbox/profiles`), and Import/Export.
  - **Simulation Mode**: Test and customize mappings right in the UI without needing `/dev/uinput` permissions.

## Quick Start on Linux

### 1. Build

```bash
go build -o g502-xbox ./cmd/g502-xbox
```

*(You can also cross-compile for Linux from Windows or macOS with `GOOS=linux GOARCH=amd64 go build -o g502-xbox ./cmd/g502-xbox`.)*

### 2. One-Time Permissions Setup (No `sudo` needed afterwards)

```bash
chmod +x scripts/setup-udev.sh
sudo ./scripts/setup-udev.sh
```

Log out and back in (or run `newgrp input`) so your user picks up the `input` group for `/dev/input/event*` and `/dev/uinput`.

### 3. Launch the Interface

```bash
./g502-xbox
```

This starts the local server at `http://127.0.0.1:8742` and opens the remapping interface in your default desktop browser.

### 4. Headless / CLI Usage

```bash
# Inspect detected input devices and uinput permissions
./g502-xbox --list-devices

# Run headless with the FPS preset and exclusive mouse grab
./g502-xbox --headless --profile g502-fps --grab

# Preview / test UI in simulation mode
./g502-xbox --sim --auto-start
```

## Unlocking All 11 G502 Hero Buttons on Linux (Piper)

Out of the box, Linux sees **G1 (Left)**, **G2 (Right)**, **G3 (Middle)**, **G4 (Thumb Back)**, **G5 (Thumb Forward)**, and **4-way Scroll Wheel (Up/Down/Tilt Left/Tilt Right)** — which is already enough for a complete Xbox controller using the Shift Layer!

To also map **Sniper (DPI Shift)**, **G7 (DPI Down)**, **G8 (DPI Up)**, and **G9 (Profile Cycle)** directly:

1. Install **Piper** (`sudo apt install piper` / `sudo pacman -S piper` / `sudo dnf install piper`).
2. Assign Sniper, G7, G8, and G9 to extra mouse buttons (`Button 6–8`) or unused function keys (`F13`–`F16`) in your G502 onboard memory.
3. In `g502-xbox`, ensure both detected G502 devices (mouse + companion keyboard node) are checked, then click **Capture G502 Button** to bind them.

## Default Preset (`g502-balanced`)

| G502 Input | Base Layer (Layer 1) | Shift Layer (Hold G4) |
|---|---|---|
| Optical Sensor | Left Stick | Right Stick |
| Left Click (G1) | `A` | `LT` |
| Right Click (G2) | `B` | `RT` |
| Middle Click (G3) | `X` | `RS` |
| Thumb Forward (G5) | `Y` | `MENU` |
| Thumb Back (G4) | **Hold Shift (Layer 2)** | — |
| Scroll Up | `RB` | `D-Pad Up` |
| Scroll Down | `LB` | `D-Pad Down` |
| Wheel Tilt Left | `LT` | `D-Pad Left` |
| Wheel Tilt Right | `RT` | `D-Pad Right` |
| Sniper (if mapped) | `LS` | `VIEW` |
| G7 (if mapped) | `VIEW` | `GUIDE` |
| G8 (if mapped) | `MENU` | — |
| G9 (`F13`, if mapped) | `GUIDE` | — |

## Project Structure

- `cmd/g502-xbox/main.go` — CLI flags, signal handling, desktop launcher
- `internal/evdev/` — Pure-Go Linux `evdev` device discovery, G502 auto-detection, epoll reader, `EVIOCGRAB`, and input code catalog
- `internal/xbox/` — Pure-Go Linux `/dev/uinput` Xbox One S controller emulator + simulated controller
- `internal/profile/` — Remap profile schema, G502 presets, and JSON store
- `internal/mapper/` — 120Hz real-time remapping engine (layers, scroll pulses, analog stick physics, learn mode, safety ungrab chord)
- `internal/web/` — HTTP REST + SSE API and embedded desktop UI (`static/`)

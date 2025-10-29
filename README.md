<p align="center" style="text-align: center">
  <img src="./frontend/src/assets/images/logo-hikari.png" width="55%" alt="HikariPunch"><br/>
</p>

A lightweight auto-clicker application built with Wails. Configure multiple click locations and trigger them with keyboard shortcuts for automated clicking tasks.

<div align="center">
<strong>
<samp>

[English](README.md) · [简体中文](README.zh-Hans.md)

</samp>
</strong>
</div>

## Features

- **Profile Management**: Create, edit, duplicate, and delete profiles with multiple click locations
- **Keyboard Shortcuts**: Assign keys (A-Z) to trigger clicks at specific screen positions
- **Configurable Intervals**: Set custom click intervals (minimum 10ms) or single-click mode
- **Percentage-Based Coordinates**: Click locations stored as percentages for multi-monitor compatibility
- **Live Profile Watching**: Automatically detects changes to profile files on disk
- **Theme Support**: Light, dark, and system theme options
- **Platform**: Windows only for now

## How to Use

### Creating a Profile

1. Launch HikariPunch
2. Click the **"+"** button in the toolbar to create a new profile
3. Give your profile a descriptive name

### Adding Click Locations

1. Select a profile from the dropdown menu
2. Click **"+"** at the bottom to add a new location
3. For each location:
   - **Key**: Click the keyboard button and press a key (A-Z) to assign
   - **Mouse**: Click the mouse pointer button, then click anywhere on screen to capture coordinates
   - **X/Y**: Fine-tune coordinates (0-100% of screen width/height)
   - **Interval**: Set click interval in milliseconds (0 for single click)
   - **Note**: Add an optional description

### Activating Auto-Clicking

1. Ensure all locations are configured correctly
2. Click **Save** if you made changes
3. Toggle the **"Activate"** switch to ON
4. Press and hold assigned keys to trigger auto-clicking
5. Release keys to stop clicking

### Settings

Click the settings icon (⚙️) to configure:

- **Theme**: Choose between System, Dark, or Light mode
- **Default Interval**: Set default click interval for new locations
- **Profiles Folder**: Change where profile files are stored

### Note on Antivirus Software

This application uses `robotgo` to listen for global keyboard events and simulate mouse clicks, which are core functions for its auto-clicking capabilities. Due to this behavior, some antivirus or security software may flag HikariPunch as suspicious (e.g., as a keylogger or malware). **This is a false positive.**
The application is fully open-source. You are welcome to review the code to verify its safety. If you encounter any issues, you may need to add an exception for HikariPunch in your antivirus software settings.

## TODO

The following features and improvements are planned for future releases:

### 1. True Cross-Platform Support
While the application is built with cross-platform frameworks (Wails, Go), full testing and optimization for macOS and Linux are still needed. Currently, the application has been primarily developed and tested on Windows. Platform-specific issues may exist, particularly around:
- Keyboard hooking behavior differences across operating systems
- Screen coordinate handling on multi-monitor setups
- Permission requirements (accessibility permissions on macOS, input capture on Linux)

### 2. GitHub CI/CD Pipeline
Automated builds through GitHub Actions are not yet implemented. Due to `robotgo`'s dependency on C++ compilation (CGO), setting up CI/CD is complex and requires:
- Platform-specific build environments (Windows, macOS, Linux)
- C/C++ toolchain installation
- Cross-compilation configuration
- Platform-specific code signing (especially for macOS)

Contributions and expertise in this area are welcome!

### 3. Internationalization (i18n)
The application currently only supports English UI. Planned language support includes:
- Chinese (Simplified & Traditional)
- Japanese

This will require implementing a proper i18n framework in both backend and frontend.

## Technical Stack

### Backend
- **Framework**: [Wails v2](https://wails.io/) - Go + Web UI framework
- **Language**: [Go 1.23+](https://go.dev/)
- **Libraries**:
  - [robotgo](https://github.com/go-vgo/robotgo) - Cross-platform mouse/keyboard control
  - [gohook](https://github.com/robotn/gohook) - Global keyboard/mouse event hooking
  - [fsnotify](https://github.com/fsnotify/fsnotify) - File system notifications
  - [uuid](https://github.com/google/uuid) - UUID generation

### Frontend
- **Framework**: [Svelte 5](https://svelte.dev/) (with runes)
- **Language**: [TypeScript](https://www.typescriptlang.org/)
- **Build Tool**: [Vite](https://vitejs.dev/)
- **Package Manager**: [pnpm](https://pnpm.io/)
- **Styling**: [TailwindCSS](https://tailwindcss.com/)
- **UI Components**: [shadcn-svelte](https://www.shadcn-svelte.com/)
- **Icons**: [Lucide](https://lucide.dev/)
- **App Logo**：[BlueArchive-style Logo Generator](https://symbolon.pages.dev/)
- **App Icon**: Blue Archive - Tachibana Hikari

## Building from Source

### Prerequisites
- Go 1.23 or higher
- Node.js 22+ and pnpm
- Wails v2 CLI
- C Compiler

### C Compiler Requirement (Important!)
This project uses `robotgo`, which requires a C/C++ compiler (like `gcc`) to build its CGO dependencies.

- **On Windows**: You must install a `gcc`-compatible compiler. The recommended way is to install **MinGW-w64** via MSYS2 or a standalone installer. Alternatively, you can install **Zig** and configure Go to use it as the C compiler by setting the environment variables `CC=zig cc` and `CXX=zig c++`. The build will fail without a proper C compiler setup.
- **On macOS/Linux**: `gcc` or `clang` is usually pre-installed with Xcode Command Line Tools (macOS) or build-essential packages (Linux distros).

### Development
```bash
# Install frontend dependencies
pnpm install

# Run in development mode
wails dev
```

### Production Build
```bash
# Build for your platform
wails build

# The executable will be in the build/bin directory
```

## References

- [Wails Documentation](https://wails.io/docs/introduction)
- [Svelte 5 Documentation](https://svelte.dev/docs/svelte/overview)
- [robotgo Documentation](https://github.com/go-vgo/robotgo)
- [TailwindCSS Documentation](https://tailwindcss.com/docs)

## Author

**Arumi Sakura**
- GitHub: [@arumi-s](https://github.com/arumi-s)

## License

Please check the repository for license information.

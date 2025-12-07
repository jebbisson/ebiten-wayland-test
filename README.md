# Ebiten Wayland Multi-Monitor Test

A test application built with Go and the Ebiten game engine to debug multi-monitor issues on Wayland.

## Features

- **Window/Fullscreen Toggle**: Switch between windowed and fullscreen modes
- **Monitor Selection**: Dynamically detects all connected monitors and allows switching between them
- **Timing Controls**: Adjustable delays for debugging race conditions:
  - Delay before fullscreen toggle
  - Delay after fullscreen toggle
  - Delay before monitor swap
  - Delay after monitor swap
- **Event Log**: Real-time logging of all monitor and fullscreen events with timestamps
- **Combined Actions**: Fullscreen on a specific monitor in one action

## Building

```bash
go mod tidy
go build -o ebiten-wayland-test .
```

## Running

```bash
./ebiten-wayland-test
```

For Wayland-specific testing, ensure you're running under a Wayland session.

## Controls

### Mouse
- Click buttons to trigger actions

### Keyboard
- **F**: Toggle fullscreen
- **Escape**: Exit fullscreen
- **R**: Refresh monitor list
- **1-9**: Switch to monitor 1-9

## Timing Controls

Use the +/- buttons to adjust delays (in 50ms increments):

- **Delay BEFORE fullscreen**: Wait time before executing fullscreen toggle
- **Delay AFTER fullscreen**: Wait time after fullscreen toggle completes
- **Delay BEFORE mon swap**: Wait time before switching monitors
- **Delay AFTER mon swap**: Wait time after monitor switch (used for combined fullscreen+monitor actions)

These timing controls help identify race conditions and timing-related bugs when switching monitors or toggling fullscreen on Wayland.

## Event Log

The bottom section shows a timestamped log of all events, useful for debugging:
- Monitor detection and changes
- Fullscreen state changes
- Monitor switches
- Scheduled and executed actions

## Use Cases

1. **Testing monitor hotplug**: Connect/disconnect monitors and press R to refresh
2. **Debugging fullscreen issues**: Try different timing combinations when fullscreen fails
3. **Testing multi-monitor fullscreen**: Use "Fullscreen Mon X" buttons to go fullscreen on specific monitors
4. **Identifying race conditions**: Adjust delays to find timing-sensitive bugs

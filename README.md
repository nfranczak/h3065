# Spektrum H3065 Servo Module for Viam

A [Viam](https://www.viam.com/) modular resource that drives the [Spektrum H3065 (SPMSH3065)](https://www.spektrumrc.com/product/h3065-sub-micro-digital-mid-torque-ultra-speed-metal-gear-heli-tail-servo/SPMSH3065.html) sub-micro digital heli tail servo over PWM.

**Model:** `nfranczak:servo:h3065`

## Servo Specifications

Specs sourced from the [Spektrum product page](https://www.spektrumrc.com/product/h3065-sub-micro-digital-mid-torque-ultra-speed-metal-gear-heli-tail-servo/SPMSH3065.html) and the [Spektrum Servo Comparison Chart (PDF)](https://www.horizonhobby.com/on/demandware.static/-/Sites-horizon-master/default/dw4fd5ad17/Manuals/SPM%20Servo%20Chart%20-%20Updated.pdf).

### Performance

| Spec               | @ 4.8V                  | @ 6.0V                    |
|---------------------|------------------------|----------------------------|
| **Torque**          | 12 oz-in (0.9 kg-cm)  | 15.75 oz-in (1.1 kg-cm)   |
| **Speed**           | 0.036 sec / 60 deg     | 0.029 sec / 60 deg        |

### Signal

| Spec                   | Value       |
|------------------------|-------------|
| **Operating Frequency** | 333 Hz     |
| **Center Pulse**        | 1520 us    |
| **Signal Type**         | 1520 us standard (not 760 us narrow-band) |
| **Deadband**            | 2          |
| **Programmable**        | No         |

### Physical

| Spec          | Value                    |
|---------------|--------------------------|
| **Length**     | 23.0 mm (0.91 in)       |
| **Width**      | 12.0 mm (0.47 in)       |
| **Height**     | 29.6 mm (1.17 in)       |
| **Weight**     | 12.9 g (0.46 oz)        |
| **Gear Type**  | Metal                   |
| **Motor Type** | Coreless Brushed        |
| **Bearing**    | Single Ball Bearing     |
| **Spline**     | 24T                     |
| **Wire**       | 22 AWG, 200 mm (7.87 in) |
| **Voltage**    | 4.8 - 6.0V             |
| **Use Case**   | 250 - 450 size heli tail |

### Travel Range

Spektrum does not publish the exact mechanical travel range or min/max pulse widths for this servo. Based on the 1520 us center pulse and [standard Spektrum servo conventions](https://forum.flitetest.com/index.php?threads/spektrum-servo-travel.18602/):

| Travel Setting | Pulse Range         | Offset from Center |
|----------------|---------------------|--------------------|
| **100%**       | 1100 - 1900 us     | +/- 400 us         |
| **125%**       | 1020 - 2020 us     | +/- 500 us         |

The estimated mechanical travel is approximately **90 degrees total** (+/- 45 degrees from center). This is consistent with standard sub-micro RC servos as discussed on [HeliFreak](https://www.helifreak.com/showthread.php?t=263175) and [RCHelicopterFun](https://www.rchelicopterfun.com/rc-servos.html).

## How It Works

The module converts angle commands (0 to `max_angle_deg`) into PWM duty cycles:

1. The requested angle is linearly mapped to a pulse width within `[min_pulse_us, max_pulse_us]`
2. The pulse width is converted to a duty cycle ratio against the 333 Hz period (~3003 us)
3. The duty cycle is sent to the board's GPIO pin via `SetPWM`

```
angle 0   --> min_pulse_us (1100 us) --> duty cycle ~0.3663
angle 45  --> center       (1500 us) --> duty cycle ~0.4995
angle 90  --> max_pulse_us (1900 us) --> duty cycle ~0.6327
```

Since this servo has no position feedback, `Position()` returns the last commanded angle and `IsMoving()` always returns false. Calling `Stop()` sets the duty cycle to 0, which cuts the PWM signal and lets the servo go idle (no holding torque).

## Configuration

### Attributes

| Name            | Type   | Inclusion | Default | Description                                          |
|-----------------|--------|-----------|---------|------------------------------------------------------|
| `pin`           | string | Required  |         | PWM-capable GPIO pin name on the board               |
| `board`         | string | Required  |         | Name of the board component providing the pin        |
| `min_pulse_us`  | float  | Optional  | 1100    | Minimum pulse width in microseconds (0 deg position) |
| `max_pulse_us`  | float  | Optional  | 1900    | Maximum pulse width in microseconds (max deg position) |
| `max_angle_deg` | int    | Optional  | 90      | Maximum servo travel in degrees                      |

### Minimal Configuration

```json
{
  "pin": "32",
  "board": "pi"
}
```

### Full Configuration

```json
{
  "pin": "32",
  "board": "pi",
  "min_pulse_us": 1100,
  "max_pulse_us": 1900,
  "max_angle_deg": 90
}
```

### Viam Machine Config Example

```json
{
  "components": [
    {
      "name": "my-board",
      "api": "rdk:component:board",
      "model": "pi"
    },
    {
      "name": "tail-servo",
      "api": "rdk:component:servo",
      "model": "nfranczak:servo:h3065",
      "depends_on": ["my-board"],
      "attributes": {
        "pin": "32",
        "board": "my-board"
      }
    }
  ],
  "modules": [
    {
      "name": "h3065-module",
      "type": "registry",
      "module_id": "nfranczak:servo"
    }
  ]
}
```

### Tuning Pulse Widths

The default 1100-1900 us range corresponds to Spektrum's 100% travel setting. If your setup needs more or less travel:

- **Wider travel (125%):** set `min_pulse_us: 1020` and `max_pulse_us: 2020`
- **Narrower / safer range:** increase min and decrease max (e.g., `1200` / `1800`)
- **Match your radio endpoints:** use your transmitter's servo monitor to read the actual pulse widths at full deflection and enter those values

> **Warning:** Pushing pulse widths beyond the servo's mechanical limits can stall the motor and damage gears or burn out the servo. Start conservative and widen gradually.

## Building

```bash
cd h3065/
go mod tidy
make module.tar.gz
```

The build output is `module.tar.gz`, ready for upload to the [Viam Registry](https://app.viam.com/).

Supported platforms (from `meta.json`):
- `linux/amd64`
- `linux/arm64`
- `darwin/arm64`
- `windows/amd64`

## References

- [Spektrum H3065 Product Page](https://www.spektrumrc.com/product/h3065-sub-micro-digital-mid-torque-ultra-speed-metal-gear-heli-tail-servo/SPMSH3065.html)
- [Spektrum Servo Comparison Chart (PDF)](https://www.horizonhobby.com/on/demandware.static/-/Sites-horizon-master/default/dw4fd5ad17/Manuals/SPM%20Servo%20Chart%20-%20Updated.pdf)
- [ServoDatabase - H3065](https://servodatabase.com/servo/spektrum/h3065)
- [AMain Hobbies - H3065 Listing](https://www.amainhobbies.com/spektrum-rc-h3065-micro-tail-servo-spmsh3065/p965721)
- [FliteTest Forum - Spektrum Servo Travel](https://forum.flitetest.com/index.php?threads/spektrum-servo-travel.18602/)
- [HeliFreak - Servo Basics and Pulse Widths](https://www.helifreak.com/showthread.php?t=263175)
- [HeliFreak - 1520 vs 760 Discussion](https://www.helifreak.com/showthread.php?t=807115)
- [Spirit System Forum - 1520us vs 760us Servos](https://forum.spirit-system.com/viewtopic.php?t=6252)
- [RC Helicopter Fun - RC Servos Overview](https://www.rchelicopterfun.com/rc-servos.html)
- [Viam Servo Component Docs](https://docs.viam.com/operate/reference/components/servo/)
- [Viam Modular Resources](https://docs.viam.com/operate/get-started/other-hardware/)

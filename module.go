package h3065

import (
	"context"
	"fmt"
	"sync"

	"go.viam.com/rdk/components/board"
	servo "go.viam.com/rdk/components/servo"
	"go.viam.com/rdk/logging"
	"go.viam.com/rdk/resource"
)

var (
	H3065 = resource.NewModel("nfranczak", "servo", "h3065")
)

const (
	defaultMinPulseUs  = 1100.0
	defaultMaxPulseUs  = 1900.0
	defaultMaxAngleDeg = 90
	pwmFreqHz          = 333
	pwmPeriodUs        = 1000000.0 / pwmFreqHz // ~3003us at 333Hz
	centerPulseUs      = 1520.0
)

func init() {
	resource.RegisterComponent(servo.API, H3065,
		resource.Registration[servo.Servo, *Config]{
			Constructor: newh3065,
		},
	)
}

type Config struct {
	Pin         string   `json:"pin"`
	Board       string   `json:"board"`
	MinPulseUs  *float64 `json:"min_pulse_us,omitempty"`
	MaxPulseUs  *float64 `json:"max_pulse_us,omitempty"`
	MaxAngleDeg *uint32  `json:"max_angle_deg,omitempty"`
}

func (cfg *Config) Validate(path string) ([]string, []string, error) {
	if cfg.Board == "" {
		return nil, nil, fmt.Errorf("%s: missing required field 'board'", path)
	}
	if cfg.Pin == "" {
		return nil, nil, fmt.Errorf("%s: missing required field 'pin'", path)
	}
	if cfg.MinPulseUs != nil && cfg.MaxPulseUs != nil && *cfg.MinPulseUs >= *cfg.MaxPulseUs {
		return nil, nil, fmt.Errorf("%s: min_pulse_us must be less than max_pulse_us", path)
	}
	return []string{cfg.Board}, nil, nil
}

type h3065 struct {
	resource.AlwaysRebuild

	name   resource.Name
	logger logging.Logger
	cfg    *Config

	mu          sync.Mutex
	pin         board.GPIOPin
	currentDeg  uint32
	maxAngleDeg uint32
	minPulseUs  float64
	maxPulseUs  float64

	cancelCtx  context.Context
	cancelFunc func()
}

func newh3065(ctx context.Context, deps resource.Dependencies, rawConf resource.Config, logger logging.Logger) (servo.Servo, error) {
	conf, err := resource.NativeConfig[*Config](rawConf)
	if err != nil {
		return nil, err
	}
	return NewH3065(ctx, deps, rawConf.ResourceName(), conf, logger)
}

func NewH3065(ctx context.Context, deps resource.Dependencies, name resource.Name, conf *Config, logger logging.Logger) (servo.Servo, error) {
	cancelCtx, cancelFunc := context.WithCancel(context.Background())

	s := &h3065{
		name:        name,
		logger:      logger,
		cfg:         conf,
		minPulseUs:  defaultMinPulseUs,
		maxPulseUs:  defaultMaxPulseUs,
		maxAngleDeg: defaultMaxAngleDeg,
		cancelCtx:   cancelCtx,
		cancelFunc:  cancelFunc,
	}

	if conf.MinPulseUs != nil {
		s.minPulseUs = *conf.MinPulseUs
	}
	if conf.MaxPulseUs != nil {
		s.maxPulseUs = *conf.MaxPulseUs
	}
	if conf.MaxAngleDeg != nil {
		s.maxAngleDeg = *conf.MaxAngleDeg
	}

	b, err := board.FromDependencies(deps, conf.Board)
	if err != nil {
		return nil, fmt.Errorf("unable to get board %s: %w", conf.Board, err)
	}

	pin, err := b.GPIOPinByName(conf.Pin)
	if err != nil {
		return nil, fmt.Errorf("unable to get pin %s: %w", conf.Pin, err)
	}
	s.pin = pin

	if err := pin.SetPWMFreq(ctx, pwmFreqHz, nil); err != nil {
		return nil, fmt.Errorf("unable to set PWM frequency: %w", err)
	}

	logger.Infof("H3065 servo initialized on pin %s (board %s), PWM freq %dHz, pulse range %.0f-%.0fus, max angle %d deg",
		conf.Pin, conf.Board, pwmFreqHz, s.minPulseUs, s.maxPulseUs, s.maxAngleDeg)

	return s, nil
}

func (s *h3065) Name() resource.Name {
	return s.name
}

// Move moves the servo to the given angle (0 to max_angle_deg, default 180).
func (s *h3065) Move(ctx context.Context, angleDeg uint32, extra map[string]interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if angleDeg > s.maxAngleDeg {
		return fmt.Errorf("angle %d exceeds max %d degrees", angleDeg, s.maxAngleDeg)
	}

	dutyCycle := s.angleToDutyCycle(angleDeg)
	if err := s.pin.SetPWM(ctx, dutyCycle, extra); err != nil {
		return fmt.Errorf("unable to set PWM for angle %d: %w", angleDeg, err)
	}

	s.currentDeg = angleDeg
	s.logger.Debugf("moved to %d deg (duty cycle %.4f)", angleDeg, dutyCycle)
	return nil
}

// Position returns the last commanded angle in degrees.
func (s *h3065) Position(ctx context.Context, extra map[string]interface{}) (uint32, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.currentDeg, nil
}

// Stop disables the PWM signal, allowing the servo to go idle.
func (s *h3065) Stop(ctx context.Context, extra map[string]interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.pin.SetPWM(ctx, 0, extra); err != nil {
		return fmt.Errorf("unable to stop servo: %w", err)
	}
	s.logger.Debugf("servo stopped")
	return nil
}

// IsMoving returns false since this servo has no position feedback.
func (s *h3065) IsMoving(ctx context.Context) (bool, error) {
	return false, nil
}

func (s *h3065) DoCommand(ctx context.Context, cmd map[string]interface{}) (map[string]interface{}, error) {
	return nil, fmt.Errorf("no custom commands supported")
}

func (s *h3065) Close(ctx context.Context) error {
	s.cancelFunc()
	return s.Stop(ctx, nil)
}

// angleToDutyCycle converts a servo angle to a PWM duty cycle (0.0-1.0)
// using the H3065's 333Hz signal frequency.
func (s *h3065) angleToDutyCycle(angleDeg uint32) float64 {
	pulseUs := s.minPulseUs + (float64(angleDeg)/float64(s.maxAngleDeg))*(s.maxPulseUs-s.minPulseUs)
	return pulseUs / pwmPeriodUs
}

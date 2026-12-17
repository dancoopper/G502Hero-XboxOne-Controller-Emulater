package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"g502-xbox/internal/evdev"
	"g502-xbox/internal/mapper"
	"g502-xbox/internal/profile"
	"g502-xbox/internal/web"
	"g502-xbox/internal/xbox"
)

func main() {
	var (
		addr        = flag.String("addr", "127.0.0.1:8742", "HTTP address for the desktop web interface")
		profileID   = flag.String("profile", "g502-balanced", "Initial remapping profile ID")
		profileDir  = flag.String("profile-dir", "", "Directory for saved profiles (default ~/.config/g502-xbox/profiles)")
		devicesFlag = flag.String("device", "", "Comma-separated /dev/input/event* paths (auto-detects G502 if empty)")
		autoStart   = flag.Bool("auto-start", false, "Automatically start the virtual Xbox controller on launch")
		headless    = flag.Bool("headless", false, "Run without the web interface (implies --auto-start)")
		grab        = flag.Bool("grab", false, "Exclusively grab mouse input on start (hold LMB+RMB+Middle 1.5s to emergency ungrab)")
		sim         = flag.Bool("sim", false, "Run in simulation mode without /dev/uinput")
		noOpen      = flag.Bool("no-open", false, "Do not automatically open the interface in your browser")
		listDevs    = flag.Bool("list-devices", false, "List discovered Linux input devices and exit")
	)
	flag.Parse()

	if *listDevs {
		printDevices()
		return
	}

	store, err := profile.NewStore(*profileDir)
	if err != nil {
		log.Fatalf("initialize profile store: %v", err)
	}

	initialProf, ok := store.Get(*profileID)
	if !ok {
		all := store.List()
		if len(all) == 0 {
			log.Fatalf("no profiles available")
		}
		log.Printf("profile %q not found; falling back to %q", *profileID, all[0].ID)
		initialProf = all[0]
	}

	engine := mapper.NewEngine(initialProf)

	// Graceful shutdown ensures EVIOCGRAB is released and virtual Xbox uinput device is destroyed.
	sigCtx, stopSig := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSig()

	if *headless || *autoStart {
		devs := resolveStartDevices(*devicesFlag, *sim)
		if err := engine.Start(devs, *sim, *grab); err != nil {
			if *headless {
				log.Fatalf("failed to start virtual Xbox controller: %v", err)
			}
			log.Printf("auto-start failed (you can start from the UI): %v", err)
		} else {
			log.Printf("Virtual Xbox One controller active (profile=%s, devices=%v, grab=%v, sim=%v)",
				initialProf.ID, devs, *grab, *sim)
		}
	}

	if *headless {
		log.Println("Running in headless mode. Press Ctrl+C to stop.")
		<-sigCtx.Done()
		log.Println("Shutting down...")
		_ = engine.Stop()
		return
	}

	srv := web.NewServer(engine, store)
	httpServer := &http.Server{
		Addr:              *addr,
		Handler:           srv,
		ReadHeaderTimeout: 10 * time.Second,
	}

	url := "http://" + *addr
	log.Printf("G502 Hero → Xbox One Interface listening at %s", url)
	if !*noOpen {
		go func() {
			time.Sleep(250 * time.Millisecond)
			web.OpenBrowser(url)
		}()
	}

	errCh := make(chan error, 1)
	go func() {
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		if err != nil {
			log.Fatalf("http server error: %v", err)
		}
	case <-sigCtx.Done():
		log.Println("Shutting down cleanly...")
	}

	_ = engine.Stop()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(shutdownCtx)
}

func resolveStartDevices(flagVal string, sim bool) []string {
	if sim {
		return []string{"sim://g502"}
	}
	if strings.TrimSpace(flagVal) != "" {
		parts := strings.Split(flagVal, ",")
		out := make([]string, 0, len(parts))
		for _, p := range parts {
			if s := strings.TrimSpace(p); s != "" {
				out = append(out, s)
			}
		}
		return out
	}

	devs, err := evdev.DiscoverDevices()
	if err != nil {
		return nil
	}
	var g502Paths []string
	var fallbackMouse []string
	for _, d := range devs {
		if !d.Readable {
			continue
		}
		if d.IsG502 {
			g502Paths = append(g502Paths, d.Path)
		} else if d.HasMouseBtns && len(fallbackMouse) == 0 {
			fallbackMouse = append(fallbackMouse, d.Path)
		}
	}
	if len(g502Paths) > 0 {
		return g502Paths
	}
	return fallbackMouse
}

func printDevices() {
	uinputOK, uinputMsg := xbox.UInputStatus()
	fmt.Printf("uinput status: ok=%v (%s)\n\n", uinputOK, uinputMsg)

	devs, err := evdev.DiscoverDevices()
	if err != nil {
		log.Fatalf("discover devices: %v", err)
	}
	if len(devs) == 0 {
		fmt.Println("No /dev/input/event* devices found.")
		return
	}
	for _, d := range devs {
		tag := " "
		if d.IsG502 {
			tag = "*"
		}
		status := "readable"
		if !d.Readable {
			status = "UNREADABLE: " + d.Error
		}
		fmt.Printf("[%s] %-20s  vid=0x%04x pid=0x%04x  %-38s  (%s)\n",
			tag, d.Path, d.Vendor, d.Product, d.Name, status)
	}
	fmt.Println("\n[*] = Detected Logitech G502 device")
}

//go:build linux

package evdev

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

const (
	iocWrite = 1
	iocRead  = 2
)

func ioc(dir, typ, nr, size uintptr) uintptr {
	return (dir << 30) | (size << 16) | (typ << 8) | nr
}

type inputID struct {
	Bustype uint16
	Vendor  uint16
	Product uint16
	Version uint16
}

type linuxInputEvent struct {
	Time  syscall.Timeval
	Type  uint16
	Code  uint16
	Value int32
}

var (
	eviocGID  = ioc(iocRead, 'E', 0x02, unsafe.Sizeof(inputID{}))
	eviocGrab = ioc(iocWrite, 'E', 0x90, 4)
)

func eviocGName(size uintptr) uintptr {
	return ioc(iocRead, 'E', 0x06, size)
}

func eviocGPhys(size uintptr) uintptr {
	return ioc(iocRead, 'E', 0x07, size)
}

func eviocGBit(ev, size uintptr) uintptr {
	return ioc(iocRead, 'E', 0x20+ev, size)
}

func ioctl(fd int, req, arg uintptr) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), req, arg)
	if errno != 0 {
		return errno
	}
	return nil
}

func testBit(buf []byte, bit int) bool {
	byteIdx := bit / 8
	bitIdx := uint(bit % 8)
	if byteIdx < 0 || byteIdx >= len(buf) {
		return false
	}
	return (buf[byteIdx] & (1 << bitIdx)) != 0
}

// DiscoverDevices scans /dev/input/event* and returns metadata about every device.
func DiscoverDevices() ([]DeviceInfo, error) {
	matches, err := filepath.Glob("/dev/input/event*")
	if err != nil {
		return nil, err
	}

	// Sort numerically by event number (event2 before event10).
	sort.Slice(matches, func(i, j int) bool {
		ni := eventNumber(matches[i])
		nj := eventNumber(matches[j])
		if ni != nj {
			return ni < nj
		}
		return matches[i] < matches[j]
	})

	devices := make([]DeviceInfo, 0, len(matches))
	for _, path := range matches {
		info := probeDevice(path)
		devices = append(devices, info)
	}
	return devices, nil
}

func eventNumber(path string) int {
	base := filepath.Base(path)
	s := strings.TrimPrefix(base, "event")
	n, err := strconv.Atoi(s)
	if err != nil {
		return 1 << 30
	}
	return n
}

func probeDevice(path string) DeviceInfo {
	info := DeviceInfo{Path: path}

	fd, err := syscall.Open(path, syscall.O_RDONLY|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if err != nil {
		info.Readable = false
		info.Error = err.Error()
		// Try reading name from sysfs so the user can still see what device it is.
		if nameBytes, rerr := os.ReadFile(filepath.Join("/sys/class/input", filepath.Base(path), "device/name")); rerr == nil {
			info.Name = strings.TrimSpace(string(nameBytes))
			info.IsG502 = IsG502Device(0, 0, info.Name)
		}
		return info
	}
	defer syscall.Close(fd)
	info.Readable = true

	var id inputID
	if err := ioctl(fd, eviocGID, uintptr(unsafe.Pointer(&id))); err == nil {
		info.Vendor = id.Vendor
		info.Product = id.Product
		info.Version = id.Version
	}

	nameBuf := make([]byte, 256)
	if err := ioctl(fd, eviocGName(uintptr(len(nameBuf))), uintptr(unsafe.Pointer(&nameBuf[0]))); err == nil {
		info.Name = cString(nameBuf)
	}

	physBuf := make([]byte, 256)
	if err := ioctl(fd, eviocGPhys(uintptr(len(physBuf))), uintptr(unsafe.Pointer(&physBuf[0]))); err == nil {
		info.Phys = cString(physBuf)
	}

	evBits := make([]byte, 8)
	if err := ioctl(fd, eviocGBit(0, uintptr(len(evBits))), uintptr(unsafe.Pointer(&evBits[0]))); err == nil {
		info.HasRelAxes = testBit(evBits, int(EvRel))
		if testBit(evBits, int(EvKey)) {
			keyBits := make([]byte, 96) // covers up to key code 767
			if err := ioctl(fd, eviocGBit(uintptr(EvKey), uintptr(len(keyBits))), uintptr(unsafe.Pointer(&keyBits[0]))); err == nil {
				info.HasMouseBtns = testBit(keyBits, int(BtnLeft)) || testBit(keyBits, int(BtnRight)) || testBit(keyBits, int(BtnSide))
				info.HasKeys = testBit(keyBits, 1) || testBit(keyBits, 30) || testBit(keyBits, 59) || testBit(keyBits, 183)
			}
		}
	}

	info.IsG502 = IsG502Device(info.Vendor, info.Product, info.Name)
	return info
}

func cString(b []byte) string {
	if idx := bytes.IndexByte(b, 0); idx >= 0 {
		return string(b[:idx])
	}
	return string(b)
}

type openDev struct {
	fd   int
	path string
	name string
}

// MultiDeviceSource reads events concurrently from one or more Linux evdev nodes.
type MultiDeviceSource struct {
	ch      chan RawEvent
	epfd    int
	stopR   int
	stopW   int
	devs    map[int]*openDev
	mu      sync.Mutex
	grabbed bool
	closed  bool
	done    chan struct{}
}

// OpenDevices opens one or more /dev/input/event* paths as a unified EventSource.
func OpenDevices(paths []string) (EventSource, error) {
	if len(paths) == 0 {
		return nil, errors.New("no input devices specified")
	}

	epfd, err := syscall.EpollCreate1(syscall.EPOLL_CLOEXEC)
	if err != nil {
		return nil, fmt.Errorf("epoll_create1: %w", err)
	}

	var pipeFds [2]int
	if err := syscall.Pipe2(pipeFds[:], syscall.O_NONBLOCK|syscall.O_CLOEXEC); err != nil {
		syscall.Close(epfd)
		return nil, fmt.Errorf("pipe2: %w", err)
	}

	src := &MultiDeviceSource{
		ch:    make(chan RawEvent, 512),
		epfd:  epfd,
		stopR: pipeFds[0],
		stopW: pipeFds[1],
		devs:  make(map[int]*openDev, len(paths)),
		done:  make(chan struct{}),
	}

	stopEv := syscall.EpollEvent{
		Events: syscall.EPOLLIN,
		Fd:     int32(src.stopR),
	}
	if err := syscall.EpollCtl(epfd, syscall.EPOLL_CTL_ADD, src.stopR, &stopEv); err != nil {
		src.cleanupFds()
		return nil, fmt.Errorf("epoll_ctl add stop pipe: %w", err)
	}

	seen := make(map[string]bool)
	for _, p := range paths {
		if seen[p] {
			continue
		}
		seen[p] = true

		fd, err := syscall.Open(p, syscall.O_RDONLY|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
		if err != nil {
			src.cleanupFds()
			return nil, fmt.Errorf("open %s: %w", p, err)
		}

		name := p
		nameBuf := make([]byte, 256)
		if err := ioctl(fd, eviocGName(uintptr(len(nameBuf))), uintptr(unsafe.Pointer(&nameBuf[0]))); err == nil {
			if s := cString(nameBuf); s != "" {
				name = s
			}
		}

		ev := syscall.EpollEvent{
			Events: syscall.EPOLLIN,
			Fd:     int32(fd),
		}
		if err := syscall.EpollCtl(epfd, syscall.EPOLL_CTL_ADD, fd, &ev); err != nil {
			syscall.Close(fd)
			src.cleanupFds()
			return nil, fmt.Errorf("epoll_ctl add %s: %w", p, err)
		}

		src.devs[fd] = &openDev{fd: fd, path: p, name: name}
	}

	go src.loop()
	return src, nil
}

func (s *MultiDeviceSource) Events() <-chan RawEvent {
	return s.ch
}

func (s *MultiDeviceSource) SetGrab(grab bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return errors.New("event source is closed")
	}

	var arg uintptr
	if grab {
		arg = 1
	}

	var firstErr error
	for _, d := range s.devs {
		if err := ioctl(d.fd, eviocGrab, arg); err != nil {
			if firstErr == nil {
				firstErr = fmt.Errorf("EVIOCGRAB(%v) on %s: %w", grab, d.path, err)
			}
		}
	}

	if firstErr == nil {
		s.grabbed = grab
	} else if !grab {
		s.grabbed = false
	}
	return firstErr
}

func (s *MultiDeviceSource) Grabbed() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.grabbed
}

func (s *MultiDeviceSource) Close() error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	// Best-effort release exclusive grab before closing.
	if s.grabbed {
		for _, d := range s.devs {
			_ = ioctl(d.fd, eviocGrab, 0)
		}
		s.grabbed = false
	}
	stopW := s.stopW
	s.mu.Unlock()

	_, _ = syscall.Write(stopW, []byte{1})
	<-s.done
	s.cleanupFds()
	return nil
}

func (s *MultiDeviceSource) cleanupFds() {
	for _, d := range s.devs {
		_ = syscall.Close(d.fd)
	}
	s.devs = nil
	if s.stopR >= 0 {
		_ = syscall.Close(s.stopR)
		s.stopR = -1
	}
	if s.stopW >= 0 {
		_ = syscall.Close(s.stopW)
		s.stopW = -1
	}
	if s.epfd >= 0 {
		_ = syscall.Close(s.epfd)
		s.epfd = -1
	}
}

func (s *MultiDeviceSource) loop() {
	defer close(s.done)
	defer close(s.ch)

	evSize := int(unsafe.Sizeof(linuxInputEvent{}))
	eventsBuf := make([]linuxInputEvent, 64)
	readBuf := unsafe.Slice((*byte)(unsafe.Pointer(&eventsBuf[0])), len(eventsBuf)*evSize)
	epEvents := make([]syscall.EpollEvent, 16)

	for {
		n, err := syscall.EpollWait(s.epfd, epEvents, -1)
		if err != nil {
			if errors.Is(err, syscall.EINTR) {
				continue
			}
			return
		}

		for i := 0; i < n; i++ {
			fd := int(epEvents[i].Fd)
			if fd == s.stopR {
				return
			}

			s.mu.Lock()
			dev := s.devs[fd]
			s.mu.Unlock()
			if dev == nil {
				continue
			}

			for {
				nr, rerr := syscall.Read(fd, readBuf)
				if nr > 0 {
					count := nr / evSize
					for j := 0; j < count; j++ {
						ev := eventsBuf[j]
						if ev.Type == EvSyn || ev.Type == EvMsc {
							continue
						}
						raw := RawEvent{
							Type:       ev.Type,
							Code:       ev.Code,
							Value:      ev.Value,
							DevicePath: dev.path,
							DeviceName: dev.name,
							Timestamp:  time.Unix(int64(ev.Time.Sec), int64(ev.Time.Usec)*1000),
						}
						select {
						case s.ch <- raw:
						default:
						}
					}
				}
				if rerr != nil {
					if errors.Is(rerr, syscall.EAGAIN) || errors.Is(rerr, syscall.EWOULDBLOCK) {
						break
					}
					if errors.Is(rerr, syscall.EINTR) {
						continue
					}
					// Device disconnected (ENODEV) or unreadable: remove from epoll.
					_ = syscall.EpollCtl(s.epfd, syscall.EPOLL_CTL_DEL, fd, nil)
					break
				}
				if nr < evSize {
					break
				}
			}
		}
	}
}

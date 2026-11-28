package wol

import (
	"errors"
	"fmt"
	"io"
	"net"

	"github.com/sabhiram/go-wol/wol"

	"github.com/TheDarthMole/upswake/internal/domain/entity"
)

const MagicPacketSize = 102

var (
	ErrFailedCreateMagicPacket = errors.New("failed to create magic packet")
	ErrFailedSendWoLPacket     = errors.New("failed to send WoL packet")
	ErrExpectedPacketSize      = fmt.Errorf("magic packet sent was expected to be of size %d", MagicPacketSize)
)

type WakeOnLan struct {
	*entity.TargetServer
}

func NewWoLClient(target *entity.TargetServer) *WakeOnLan {
	return &WakeOnLan{
		target,
	}
}

func (tgt *WakeOnLan) Wake() error {
	conn, err := net.DialUDP("udp",
		nil,
		&net.UDPAddr{
			IP:   net.ParseIP(tgt.Broadcast),
			Port: tgt.Port,
		})
	if err != nil {
		return err
	}
	defer conn.Close()
	return sendMagicPacket(conn, tgt.MacAddress)
}

func sendMagicPacket(dst io.ReadWriteCloser, mac *entity.MacAddress) error {
	mp, err := newMagicPacket(mac.MAC)
	if err != nil {
		return err
	}

	size, err := dst.Write(mp)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrFailedSendWoLPacket, err)
	}

	if size != MagicPacketSize {
		return fmt.Errorf("%w: magic packet sent was %d bytes long", ErrExpectedPacketSize, size)
	}

	return nil
}

func newMagicPacket(mac string) ([]byte, error) {
	mp, err := wol.New(mac)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrFailedCreateMagicPacket, err)
	}

	return mp.Marshal()
}

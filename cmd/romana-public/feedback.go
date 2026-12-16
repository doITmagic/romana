package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"os"
	"sync"
	"time"
)

const limitaFisierFeedback = 10 << 20
const limitaZilnicaFeedback = 10

type cheieIPFeedback struct{}

func contextFeedback(ctx context.Context, ip string) context.Context {
	adresa, _ := netip.ParseAddr(ip)
	return context.WithValue(ctx, cheieIPFeedback{}, adresa.Unmap())
}

// deschideFeedback pregătește fișierul și întoarce scrierea pe care o apelează
// serverul după validarea uneltei și a codului părerii.
func deschideFeedback(cale string) (func(context.Context, string, string, string) error, error) {
	fisier, _, err := fisierFeedback(cale)
	if err != nil {
		return nil, err
	}
	if err := fisier.Close(); err != nil {
		return nil, err
	}

	var mu sync.Mutex
	var zi string
	cote := map[netip.Addr]int{}
	return func(ctx context.Context, unealta, parere, cuvant string) (err error) {
		ip, ok := ctx.Value(cheieIPFeedback{}).(netip.Addr)
		if !ok || !ip.IsValid() {
			return errors.New("feedback: lipsește adresa clientului")
		}
		mu.Lock()
		defer mu.Unlock()
		if err := ctx.Err(); err != nil {
			return err
		}

		acum := time.Now().UTC()
		if curenta := acum.Format(time.DateOnly); curenta != zi {
			clear(cote)
			zi = curenta
		}
		if cote[ip] >= limitaZilnicaFeedback {
			return errors.New("feedback: limita de 10 mesaje pe zi a fost atinsă")
		}

		mesaj := struct {
			Data    time.Time `json:"data"`
			Unealta string    `json:"unealta"`
			Parere  string    `json:"parere"`
			Cuvant  string    `json:"cuvant,omitempty"`
		}{acum, unealta, parere, cuvant}
		linie, err := json.Marshal(mesaj)
		if err != nil {
			return err
		}
		linie = append(linie, '\n')

		fisier, marime, err := fisierFeedback(cale)
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, fisier.Close()) }()
		if marime+int64(len(linie)) > limitaFisierFeedback {
			return errors.New("feedback: fișierul a atins limita de 10 MiB")
		}
		n, err := fisier.Write(linie)
		if err == nil && n != len(linie) {
			err = io.ErrShortWrite
		}
		if err != nil {
			if n > 0 {
				err = errors.Join(err, fisier.Truncate(marime))
			}
			return err
		}
		cote[ip]++
		return nil
	}, nil
}

// fisierFeedback refuză legături simbolice și fișiere cu acces pentru alți
// utilizatori. Nu scrie până nu verifică și fișierul efectiv deschis.
func fisierFeedback(cale string) (*os.File, int64, error) {
	stare, err := os.Lstat(cale)
	if errors.Is(err, os.ErrNotExist) {
		f, err := os.OpenFile(cale, os.O_WRONLY|os.O_APPEND|os.O_CREATE|os.O_EXCL, 0o600)
		return f, 0, err
	}
	if err != nil {
		return nil, 0, err
	}
	if !stare.Mode().IsRegular() || stare.Mode().Perm() != 0o600 {
		return nil, 0, fmt.Errorf("feedback: %q trebuie să fie un fișier obișnuit cu permisiuni 0600", cale)
	}
	f, err := os.OpenFile(cale, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		return nil, 0, err
	}
	deschis, err := f.Stat()
	if err != nil || !os.SameFile(stare, deschis) || deschis.Mode().Perm() != 0o600 {
		return nil, 0, errors.Join(errors.New("feedback: fișierul s-a schimbat înainte de scriere"), err, f.Close())
	}
	return f, deschis.Size(), nil
}

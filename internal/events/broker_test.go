package events

import (
	"testing"
	"time"
)

func TestTerbitkanSampaiKeSemuaPelanggan(t *testing.T) {
	b := BaruBroker(4)
	ch1, stop1 := b.Langganan()
	ch2, stop2 := b.Langganan()
	defer stop1()
	defer stop2()

	b.Terbitkan(TiketDibuat, "halo")

	for i, ch := range []<-chan Peristiwa{ch1, ch2} {
		select {
		case p := <-ch:
			if p.Jenis != TiketDibuat || p.Data != "halo" {
				t.Errorf("pelanggan %d menerima %+v", i, p)
			}
		case <-time.After(time.Second):
			t.Fatalf("pelanggan %d tidak menerima apa-apa", i)
		}
	}
}

func TestPelangganLambatTidakMemblokir(t *testing.T) {
	b := BaruBroker(1)
	_, stop := b.Langganan() // pelanggan ini tidak pernah membaca
	defer stop()

	selesai := make(chan struct{})
	go func() {
		for i := 0; i < 100; i++ {
			b.Terbitkan(ReguDiperbarui, i)
		}
		close(selesai)
	}()

	select {
	case <-selesai:
	case <-time.After(time.Second):
		t.Fatal("Terbitkan macet karena pelanggan lambat")
	}
	if b.Terbuang() != 99 { // 1 masuk buffer, 99 dibuang
		t.Errorf("terbuang = %d, seharusnya 99", b.Terbuang())
	}
}

func TestBerhentiMenutupChannelDanAmanDipanggilDuaKali(t *testing.T) {
	b := BaruBroker(1)
	ch, stop := b.Langganan()
	if b.JumlahPelanggan() != 1 {
		t.Fatal("pelanggan belum terdaftar")
	}
	stop()
	stop() // tidak boleh panic

	if _, terbuka := <-ch; terbuka {
		t.Error("channel seharusnya tertutup")
	}
	if b.JumlahPelanggan() != 0 {
		t.Error("pelanggan belum dihapus")
	}
	b.Terbitkan(TiketDibuat, nil) // tidak boleh panic walau channel sudah ditutup
}

package recursos

import (
	"sync"
);

type Mangueira struct {
	Id int;
	TiposCombustivel string;
	Ocupada bool;
	Mutex sync.Mutex;
}

type Slot struct {
	Id int;
	Ocupado bool;
	Mangueiras []*Mangueira;
	Mutex sync.Mutex;
}

type Bomba struct {
	Id int;
	TiposCombustivel []string;
	Slots []*Slot;
	Mutex sync.Mutex;
}

func NovaMangueira(id int, tipo string) *Mangueira {
	return &Mangueira{
		Id: id,
		Ocupada: false,
		TiposCombustivel: tipo,
	}
}

func NovoSlot(id int, tipos []string) *Slot {
	mangueiras := make([]*Mangueira, 0);
	for i, tipo := range tipos {
		mangueiras = append(mangueiras, NovaMangueira(i+1, tipo));
	}

	return &Slot{
		Id: id,
		Ocupado: false,
		Mangueiras: mangueiras,
	}
}

func NovaBomba(id int, tiposCombustivel []string) *Bomba {
	bomba := &Bomba{
		Id: id,
		TiposCombustivel: tiposCombustivel,
		Slots: make([]*Slot, 0),
	}

	limiteSlot1 := 2;
	if len(tiposCombustivel) < 2 {
		limiteSlot1 = len(tiposCombustivel);
	}

	tiposSlot1 := tiposCombustivel[:limiteSlot1];

	bomba.Slots = append(bomba.Slots, NovoSlot(1, tiposSlot1));

	tiposSlot2 := []string{};
	if len(tiposCombustivel) > 2 {
		tiposSlot2 = tiposCombustivel[2:];
	} else {
		tiposSlot2 = tiposCombustivel;
	}

	bomba.Slots = append(bomba.Slots, NovoSlot(2, tiposSlot2));

	return bomba;
}

func (b *Bomba) TentarOcuparRecurso (tipoCombustivelDesejado string) (*Slot, *Mangueira, bool) {
	b.Mutex.Lock();
	defer b.Mutex.Unlock();

	for _, slot := range b.Slots {
		slot.Mutex.Lock();

		if slot.Ocupado {
			slot.Mutex.Unlock()
			continue;
		}

		var mangueiraEncontrada *Mangueira;
		for _, mangueira := range slot.Mangueiras {
			if mangueira.TiposCombustivel == tipoCombustivelDesejado && !mangueira.Ocupada {
				mangueiraEncontrada = mangueira;
				break;
			}
		}

		if mangueiraEncontrada != nil {
			slot.Ocupado = true;

			mangueiraEncontrada.Mutex.Lock();
			mangueiraEncontrada.Ocupada = true;
			mangueiraEncontrada.Mutex.Unlock();

			slot.Mutex.Unlock();

			return slot, mangueiraEncontrada, true;
		}

		slot.Mutex.Unlock();
	}

	return nil, nil, false;
}

func (b *Bomba) LiberarRecurso(slot *Slot, mangueira *Mangueira) {
	slot.Mutex.Lock();
	defer slot.Mutex.Unlock();

	mangueira.Mutex.Lock();
	defer mangueira.Mutex.Unlock();

	slot.Ocupado = false;
	mangueira.Ocupada = false;
}
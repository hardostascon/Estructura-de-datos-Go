package main

import "hash/fnv"

type par struct {
	key   string
	value interface{}
}

type TablaHash struct {
	size  int
	table [][]par
}

func NuevaTablaHash(size int) *TablaHash {
	return &TablaHash{
		size:  size,
		table: make([][]par, size),
	}

}

func (ht *TablaHash) CrearIndiceHash(key string) int {
	h := fnv.New32a()
	h.Write([]byte(key))
	return int(h.Sum32()) % ht.size

}

func (ht *TablaHash) AgregarTablaHash(key string, value interface{}) {
	indice := ht.CrearIndiceHash(key)
	for i, p := range ht.table[indice] {
		if p.key == key {
			ht.table[indice][i].value = value
			return
		}
	}
	ht.table[indice] = append(ht.table[indice], par{key, value})
}

func (ht *TablaHash) ObtenerTablaHash(key string) (interface{}, bool) {
	indice := ht.CrearIndiceHash(key)
	for _, p := range ht.table[indice] {
		if p.key == key {
			return p.value, true
		}
	}
	return nil, false
}

func (ht *TablaHash) EliminarTablaHash(key string) bool {
	indice := ht.CrearIndiceHash(key)
	for i, p := range ht.table[indice] {
		if p.key == key {
			ht.table[indice] = append(ht.table[indice][:i], ht.table[indice][i+1:]...)
			return true
		}
	}
	return false
}

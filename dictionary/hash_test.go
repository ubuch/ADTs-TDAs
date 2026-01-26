package dictionary_test

import (
	ADTDictionary "adts/dictionary"
	"fmt"
	"github.com/stretchr/testify/require"
	"testing"
)

var TAMS_VOLUMEN = []int{12500, 25000, 50000, 100000, 200000, 400000}

func TestDiccionarioVacio(t *testing.T) {
	t.Log("Checks that an empty dictionary has no keys")
	dic := ADTDictionary.CreateClosedHash[string, string]()
	require.EqualValues(t, 0, dic.Size())
	require.False(t, dic.Contains("A"))
	require.PanicsWithValue(t, "The key does not exist in the dictionary", func() { dic.Get("A") })
	require.PanicsWithValue(t, "The key does not exist in the dictionary", func() { dic.Delete("A") })
}

func TestDiccionarioClaveDefault(t *testing.T) {
	t.Log("Prueba sobre un Hash vacío que si justo buscamos la clave que es el default del tipo de dato, " +
		"sigue sin existir")
	dic := ADTDictionary.CreateClosedHash[string, string]()
	require.False(t, dic.Contains(""))
	require.PanicsWithValue(t, "The key does not exist in the dictionary", func() { dic.Get("") })
	require.PanicsWithValue(t, "The key does not exist in the dictionary", func() { dic.Delete("") })

	dicNum := ADTDictionary.CreateClosedHash[int, string]()
	require.False(t, dicNum.Contains(0))
	require.PanicsWithValue(t, "The key does not exist in the dictionary", func() { dicNum.Get(0) })
	require.PanicsWithValue(t, "The key does not exist in the dictionary", func() { dicNum.Delete(0) })
}

func TestUnElement(t *testing.T) {
	t.Log("Comprueba que Diccionario con un elemento tiene esa Clave, unicamente")
	dic := ADTDictionary.CreateClosedHash[string, int]()
	dic.Put("A", 10)
	require.EqualValues(t, 1, dic.Size())
	require.True(t, dic.Contains("A"))
	require.False(t, dic.Contains("B"))
	require.EqualValues(t, 10, dic.Get("A"))
	require.PanicsWithValue(t, "The key does not exist in the dictionary", func() { dic.Get("B") })
}

func TestDiccionarioPut(t *testing.T) {
	t.Log("Guarda algunos pocos elementos en el diccionario, y se comprueba que en todo momento funciona acorde")
	clave1 := "Gato"
	clave2 := "Perro"
	clave3 := "Vaca"
	valor1 := "miau"
	valor2 := "guau"
	valor3 := "moo"
	claves := []string{clave1, clave2, clave3}
	valores := []string{valor1, valor2, valor3}

	dic := ADTDictionary.CreateClosedHash[string, string]()
	require.False(t, dic.Contains(claves[0]))
	require.False(t, dic.Contains(claves[0]))
	dic.Put(claves[0], valores[0])
	require.EqualValues(t, 1, dic.Size())
	require.True(t, dic.Contains(claves[0]))
	require.True(t, dic.Contains(claves[0]))
	require.EqualValues(t, valores[0], dic.Get(claves[0]))
	require.EqualValues(t, valores[0], dic.Get(claves[0]))

	require.False(t, dic.Contains(claves[1]))
	require.False(t, dic.Contains(claves[2]))
	dic.Put(claves[1], valores[1])
	require.True(t, dic.Contains(claves[0]))
	require.True(t, dic.Contains(claves[1]))
	require.EqualValues(t, 2, dic.Size())
	require.EqualValues(t, valores[0], dic.Get(claves[0]))
	require.EqualValues(t, valores[1], dic.Get(claves[1]))

	require.False(t, dic.Contains(claves[2]))
	dic.Put(claves[2], valores[2])
	require.True(t, dic.Contains(claves[0]))
	require.True(t, dic.Contains(claves[1]))
	require.True(t, dic.Contains(claves[2]))
	require.EqualValues(t, 3, dic.Size())
	require.EqualValues(t, valores[0], dic.Get(claves[0]))
	require.EqualValues(t, valores[1], dic.Get(claves[1]))
	require.EqualValues(t, valores[2], dic.Get(claves[2]))
}

func TestReemplazoDato(t *testing.T) {
	t.Log("Guarda un par de claves, y luego vuelve a Put, buscando que el dato se haya reemplazado")
	clave := "Gato"
	clave2 := "Perro"
	dic := ADTDictionary.CreateClosedHash[string, string]()
	dic.Put(clave, "miau")
	dic.Put(clave2, "guau")
	require.True(t, dic.Contains(clave))
	require.True(t, dic.Contains(clave2))
	require.EqualValues(t, "miau", dic.Get(clave))
	require.EqualValues(t, "guau", dic.Get(clave2))
	require.EqualValues(t, 2, dic.Size())

	dic.Put(clave, "miu")
	dic.Put(clave2, "baubau")
	require.True(t, dic.Contains(clave))
	require.True(t, dic.Contains(clave2))
	require.EqualValues(t, 2, dic.Size())
	require.EqualValues(t, "miu", dic.Get(clave))
	require.EqualValues(t, "baubau", dic.Get(clave2))
}

func TestReemplazoDatoHopscotch(t *testing.T) {
	t.Log("Guarda bastantes claves, y luego reemplaza sus datos. Luego valida que todos los datos sean " +
		"correctos. Para una implementación Hopscotch, detecta errores al hacer lugar o Put elementos.")

	dic := ADTDictionary.CreateClosedHash[int, int]()
	for i := 0; i < 500; i++ {
		dic.Put(i, i)
	}
	for i := 0; i < 500; i++ {
		dic.Put(i, 2*i)
	}
	ok := true
	for i := 0; i < 500 && ok; i++ {
		ok = dic.Get(i) == 2*i
	}
	require.True(t, ok, "Los elementos no fueron actualizados correctamente")
}

func TestDiccionarioDelete(t *testing.T) {
	t.Log("Guarda algunos pocos elementos en el diccionario, y se los borra, revisando que en todo momento " +
		"el diccionario se comporte de manera adecuada")
	clave1 := "Gato"
	clave2 := "Perro"
	clave3 := "Vaca"
	valor1 := "miau"
	valor2 := "guau"
	valor3 := "moo"
	claves := []string{clave1, clave2, clave3}
	valores := []string{valor1, valor2, valor3}
	dic := ADTDictionary.CreateClosedHash[string, string]()

	require.False(t, dic.Contains(claves[0]))
	require.False(t, dic.Contains(claves[0]))
	dic.Put(claves[0], valores[0])
	dic.Put(claves[1], valores[1])
	dic.Put(claves[2], valores[2])

	require.True(t, dic.Contains(claves[2]))
	require.EqualValues(t, valores[2], dic.Delete(claves[2]))
	require.PanicsWithValue(t, "The key does not exist in the dictionary", func() { dic.Delete(claves[2]) })
	require.EqualValues(t, 2, dic.Size())
	require.False(t, dic.Contains(claves[2]))

	require.True(t, dic.Contains(claves[0]))
	require.EqualValues(t, valores[0], dic.Delete(claves[0]))
	require.PanicsWithValue(t, "The key does not exist in the dictionary", func() { dic.Delete(claves[0]) })
	require.EqualValues(t, 1, dic.Size())
	require.False(t, dic.Contains(claves[0]))
	require.PanicsWithValue(t, "The key does not exist in the dictionary", func() { dic.Get(claves[0]) })

	require.True(t, dic.Contains(claves[1]))
	require.EqualValues(t, valores[1], dic.Delete(claves[1]))
	require.PanicsWithValue(t, "The key does not exist in the dictionary", func() { dic.Delete(claves[1]) })
	require.EqualValues(t, 0, dic.Size())
	require.False(t, dic.Contains(claves[1]))
	require.PanicsWithValue(t, "The key does not exist in the dictionary", func() { dic.Get(claves[1]) })
}

func TestReutlizacionDeBorrados(t *testing.T) {
	t.Log("Prueba de caja blanca: revisa, para el caso que fuere un HashCerrado, que no haya problema " +
		"reinsertando un elemento borrado")
	dic := ADTDictionary.CreateClosedHash[string, string]()
	clave := "hola"
	dic.Put(clave, "mundo!")
	dic.Delete(clave)
	require.EqualValues(t, 0, dic.Size())
	require.False(t, dic.Contains(clave))
	dic.Put(clave, "mundooo!")
	require.True(t, dic.Contains(clave))
	require.EqualValues(t, 1, dic.Size())
	require.EqualValues(t, "mundooo!", dic.Get(clave))
}

func TestConClavesNumericas(t *testing.T) {
	t.Log("Valida que no solo funcione con strings")
	dic := ADTDictionary.CreateClosedHash[int, string]()
	clave := 10
	valor := "Gatito"

	dic.Put(clave, valor)
	require.EqualValues(t, 1, dic.Size())
	require.True(t, dic.Contains(clave))
	require.EqualValues(t, valor, dic.Get(clave))
	require.EqualValues(t, valor, dic.Delete(clave))
	require.False(t, dic.Contains(clave))
}

func TestConClavesStructs(t *testing.T) {
	t.Log("Valida que tambien funcione con estructuras mas complejas")
	type basico struct {
		a string
		b int
	}
	type avanzado struct {
		w int
		x basico
		y basico
		z string
	}

	dic := ADTDictionary.CreateClosedHash[avanzado, int]()

	a1 := avanzado{w: 10, z: "hola", x: basico{a: "mundo", b: 8}, y: basico{a: "!", b: 10}}
	a2 := avanzado{w: 10, z: "aloh", x: basico{a: "odnum", b: 14}, y: basico{a: "!", b: 5}}
	a3 := avanzado{w: 10, z: "hello", x: basico{a: "world", b: 8}, y: basico{a: "!", b: 4}}

	dic.Put(a1, 0)
	dic.Put(a2, 1)
	dic.Put(a3, 2)

	require.True(t, dic.Contains(a1))
	require.True(t, dic.Contains(a2))
	require.True(t, dic.Contains(a3))
	require.EqualValues(t, 0, dic.Get(a1))
	require.EqualValues(t, 1, dic.Get(a2))
	require.EqualValues(t, 2, dic.Get(a3))
	dic.Put(a1, 5)
	require.EqualValues(t, 5, dic.Get(a1))
	require.EqualValues(t, 2, dic.Get(a3))
	require.EqualValues(t, 5, dic.Delete(a1))
	require.False(t, dic.Contains(a1))
	require.EqualValues(t, 2, dic.Get(a3))

}

func TestClaveVacia(t *testing.T) {
	t.Log("Guardamos una clave vacía (i.e. \"\") y deberia funcionar sin problemas")
	dic := ADTDictionary.CreateClosedHash[string, string]()
	clave := ""
	dic.Put(clave, clave)
	require.True(t, dic.Contains(clave))
	require.EqualValues(t, 1, dic.Size())
	require.EqualValues(t, clave, dic.Get(clave))
}

func TestValorNulo(t *testing.T) {
	t.Log("Probamos que el valor puede ser nil sin problemas")
	dic := ADTDictionary.CreateClosedHash[string, *int]()
	clave := "Pez"
	dic.Put(clave, nil)
	require.True(t, dic.Contains(clave))
	require.EqualValues(t, 1, dic.Size())
	require.EqualValues(t, (*int)(nil), dic.Get(clave))
	require.EqualValues(t, (*int)(nil), dic.Delete(clave))
	require.False(t, dic.Contains(clave))
}

func TestCadenaLargaParticular(t *testing.T) {
	t.Log("Se han visto casos problematicos al utilizar la funcion de hashing de K&R, por lo que " +
		"se agrega una prueba con dicha funcion de hashing y una cadena muy larga")
	// El caracter '~' es el de mayor valor en ASCII (126).
	claves := make([]string, 10)
	cadena := "%d~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~" +
		"~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~"
	dic := ADTDictionary.CreateClosedHash[string, string]()
	valores := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J"}
	for i := 0; i < 10; i++ {
		claves[i] = fmt.Sprintf(cadena, i)
		dic.Put(claves[i], valores[i])
	}
	require.EqualValues(t, 10, dic.Size())

	ok := true
	for i := 0; i < 10 && ok; i++ {
		ok = dic.Get(claves[i]) == valores[i]
	}

	require.True(t, ok, "Get clave larga funciona")
}

func TestPutYDeleteRepetidasVeces(t *testing.T) {
	t.Log("Esta prueba guarda y borra repetidas veces. Esto lo hacemos porque un error comun es no considerar " +
		"los borrados para agrandar en un Hash Cerrado. Si no se agranda, muy probablemente se quede en un ciclo " +
		"infinito")

	dic := ADTDictionary.CreateClosedHash[int, int]()
	for i := 0; i < 1000; i++ {
		dic.Put(i, i)
		require.True(t, dic.Contains(i))
		dic.Delete(i)
		require.False(t, dic.Contains(i))
	}
}

func buscar(clave string, claves []string) int {
	for i, c := range claves {
		if c == clave {
			return i
		}
	}
	return -1
}

func TestIteratorInternoClaves(t *testing.T) {
	t.Log("Valida que todas las claves sean recorridas (y una única vez) con el Iterator interno")
	clave1 := "Gato"
	clave2 := "Perro"
	clave3 := "Vaca"
	claves := []string{clave1, clave2, clave3}
	dic := ADTDictionary.CreateClosedHash[string, *int]()
	dic.Put(claves[0], nil)
	dic.Put(claves[1], nil)
	dic.Put(claves[2], nil)

	cs := []string{"", "", ""}
	Size := 0
	cantPtr := &Size

	dic.Iterate(func(clave string, dato *int) bool {
		cs[Size] = clave
		*cantPtr = *cantPtr + 1
		return true
	})

	require.EqualValues(t, 3, Size)
	require.NotEqualValues(t, -1, buscar(cs[0], claves))
	require.NotEqualValues(t, -1, buscar(cs[1], claves))
	require.NotEqualValues(t, -1, buscar(cs[2], claves))
	require.NotEqualValues(t, cs[0], cs[1])
	require.NotEqualValues(t, cs[0], cs[2])
	require.NotEqualValues(t, cs[2], cs[1])
}

func TestIteratorInternoValores(t *testing.T) {
	t.Log("Valida que los datos sean recorridas correctamente (y una única vez) con el Iterator interno")
	clave1 := "Gato"
	clave2 := "Perro"
	clave3 := "Vaca"
	clave4 := "Burrito"
	clave5 := "Hamster"

	dic := ADTDictionary.CreateClosedHash[string, int]()
	dic.Put(clave1, 6)
	dic.Put(clave2, 2)
	dic.Put(clave3, 3)
	dic.Put(clave4, 4)
	dic.Put(clave5, 5)

	factorial := 1
	ptrFactorial := &factorial
	dic.Iterate(func(_ string, dato int) bool {
		*ptrFactorial *= dato
		return true
	})

	require.EqualValues(t, 720, factorial)
}

func TestIteratorInternoValoresConBorrados(t *testing.T) {
	t.Log("Valida que los datos sean recorridas correctamente (y una única vez) con el Iterator interno, sin recorrer datos borrados")
	clave0 := "Elefante"
	clave1 := "Gato"
	clave2 := "Perro"
	clave3 := "Vaca"
	clave4 := "Burrito"
	clave5 := "Hamster"

	dic := ADTDictionary.CreateClosedHash[string, int]()
	dic.Put(clave0, 7)
	dic.Put(clave1, 6)
	dic.Put(clave2, 2)
	dic.Put(clave3, 3)
	dic.Put(clave4, 4)
	dic.Put(clave5, 5)

	dic.Delete(clave0)

	factorial := 1
	ptrFactorial := &factorial
	dic.Iterate(func(_ string, dato int) bool {
		*ptrFactorial *= dato
		return true
	})

	require.EqualValues(t, 720, factorial)
}

func ejecutarPruebaVolumen(b *testing.B, n int) {
	dic := ADTDictionary.CreateClosedHash[string, int]()

	claves := make([]string, n)
	valores := make([]int, n)

	/* Inserta 'n' parejas en el hash */
	for i := 0; i < n; i++ {
		valores[i] = i
		claves[i] = fmt.Sprintf("%08d", i)
		dic.Put(claves[i], valores[i])
	}

	require.EqualValues(b, n, dic.Size(), "La Size de elementos es incorrecta")

	/* Verifica que devuelva los valores correctos */
	ok := true
	for i := 0; i < n; i++ {
		ok = dic.Contains(claves[i])
		if !ok {
			break
		}
		ok = dic.Get(claves[i]) == valores[i]
		if !ok {
			break
		}
	}

	require.True(b, ok, "Contains y Get con muchos elementos no funciona correctamente")
	require.EqualValues(b, n, dic.Size(), "La Size de elementos es incorrecta")

	/* Verifica que borre y devuelva los valores correctos */
	for i := 0; i < n; i++ {
		ok = dic.Delete(claves[i]) == valores[i]
		if !ok {
			break
		}
		ok = !dic.Contains(claves[i])
		if !ok {
			break
		}
	}

	require.True(b, ok, "Delete muchos elementos no funciona correctamente")
	require.EqualValues(b, 0, dic.Size())
}

func BenchmarkDiccionario(b *testing.B) {
	b.Log("Prueba de stress del Diccionario. Prueba guardando distinta Size de elementos (muy grandes), " +
		"ejecutando muchas veces las pruebas para generar un benchmark. Valida que la Size " +
		"sea la adecuada. Luego validamos que podemos Get y ver si Contains cada una de las claves geeneradas, " +
		"y que luego podemos Delete sin problemas")
	for _, n := range TAMS_VOLUMEN {
		b.Run(fmt.Sprintf("Prueba %d elementos", n), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				ejecutarPruebaVolumen(b, n)
			}
		})
	}
}

func TestIterateDiccionarioVacio(t *testing.T) {
	t.Log("Iterate sobre diccionario vacio es simplemente tenerlo al final")
	dic := ADTDictionary.CreateClosedHash[string, int]()
	iter := dic.Iterator()
	require.False(t, iter.HasNext())
	require.PanicsWithValue(t, "The iterator has finished iterating", func() { iter.Current() })
	require.PanicsWithValue(t, "The iterator has finished iterating", func() { iter.Next() })
}

func TestDiccionarioIterate(t *testing.T) {
	t.Log("Guardamos 3 valores en un Diccionario, e iteramos validando que las claves sean todas diferentes " +
		"pero pertenecientes al diccionario. Además los valores de Current y Next van siendo correctos entre sí")
	clave1 := "Gato"
	clave2 := "Perro"
	clave3 := "Vaca"
	valor1 := "miau"
	valor2 := "guau"
	valor3 := "moo"
	claves := []string{clave1, clave2, clave3}
	valores := []string{valor1, valor2, valor3}
	dic := ADTDictionary.CreateClosedHash[string, string]()
	dic.Put(claves[0], valores[0])
	dic.Put(claves[1], valores[1])
	dic.Put(claves[2], valores[2])
	iter := dic.Iterator()

	require.True(t, iter.HasNext())
	primero, _ := iter.Current()
	require.NotEqualValues(t, -1, buscar(primero, claves))

	iter.Next()
	segundo, segundo_valor := iter.Current()
	require.NotEqualValues(t, -1, buscar(segundo, claves))
	require.EqualValues(t, valores[buscar(segundo, claves)], segundo_valor)
	require.NotEqualValues(t, primero, segundo)
	require.True(t, iter.HasNext())

	iter.Next()
	require.True(t, iter.HasNext())
	tercero, _ := iter.Current()
	require.NotEqualValues(t, -1, buscar(tercero, claves))
	require.NotEqualValues(t, primero, tercero)
	require.NotEqualValues(t, segundo, tercero)
	iter.Next()

	require.False(t, iter.HasNext())
	require.PanicsWithValue(t, "The iterator has finished iterating", func() { iter.Current() })
	require.PanicsWithValue(t, "The iterator has finished iterating", func() { iter.Next() })
}

func TestIteratorNoLlegaAlFinal(t *testing.T) {
	t.Log("Crea un Iterator y no lo avanza. Luego crea otro Iterator y lo avanza.")
	dic := ADTDictionary.CreateClosedHash[string, string]()
	claves := []string{"A", "B", "C"}
	dic.Put(claves[0], "")
	dic.Put(claves[1], "")
	dic.Put(claves[2], "")

	dic.Iterator()
	iter2 := dic.Iterator()
	iter2.Next()
	iter3 := dic.Iterator()
	primero, _ := iter3.Current()
	iter3.Next()
	segundo, _ := iter3.Current()
	iter3.Next()
	tercero, _ := iter3.Current()
	iter3.Next()
	require.False(t, iter3.HasNext())
	require.NotEqualValues(t, primero, segundo)
	require.NotEqualValues(t, tercero, segundo)
	require.NotEqualValues(t, primero, tercero)
	require.NotEqualValues(t, -1, buscar(primero, claves))
	require.NotEqualValues(t, -1, buscar(segundo, claves))
	require.NotEqualValues(t, -1, buscar(tercero, claves))
}

func TestPruebaIterateTrasBorrados(t *testing.T) {
	t.Log("Prueba de caja blanca: Esta prueba intenta verificar el comportamiento del hash abierto cuando " +
		"queda con listas vacías en su tabla. El Iterator debería ignorar las listas vacías, avanzando hasta " +
		"encontrar un elemento real.")

	clave1 := "Gato"
	clave2 := "Perro"
	clave3 := "Vaca"

	dic := ADTDictionary.CreateClosedHash[string, string]()
	dic.Put(clave1, "")
	dic.Put(clave2, "")
	dic.Put(clave3, "")
	dic.Delete(clave1)
	dic.Delete(clave2)
	dic.Delete(clave3)
	iter := dic.Iterator()

	require.False(t, iter.HasNext())
	require.PanicsWithValue(t, "The iterator has finished iterating", func() { iter.Current() })
	require.PanicsWithValue(t, "The iterator has finished iterating", func() { iter.Next() })
	dic.Put(clave1, "A")
	iter = dic.Iterator()

	require.True(t, iter.HasNext())
	c1, v1 := iter.Current()
	require.EqualValues(t, clave1, c1)
	require.EqualValues(t, "A", v1)
	iter.Next()
	require.False(t, iter.HasNext())
}

func ejecutarPruebasVolumenIterator(b *testing.B, n int) {
	dic := ADTDictionary.CreateClosedHash[string, *int]()

	claves := make([]string, n)
	valores := make([]int, n)

	/* Inserta 'n' parejas en el hash */
	for i := 0; i < n; i++ {
		claves[i] = fmt.Sprintf("%08d", i)
		valores[i] = i
		dic.Put(claves[i], &valores[i])
	}

	// Prueba de iteración sobre las claves almacenadas.
	iter := dic.Iterator()
	require.True(b, iter.HasNext())

	ok := true
	var i int
	var clave string
	var valor *int

	for i = 0; i < n; i++ {
		if !iter.HasNext() {
			ok = false
			break
		}
		c1, v1 := iter.Current()
		clave = c1
		if clave == "" {
			ok = false
			break
		}
		valor = v1
		if valor == nil {
			ok = false
			break
		}
		*valor = n
		iter.Next()
	}
	require.True(b, ok, "Iteracion en volumen no funciona correctamente")
	require.EqualValues(b, n, i, "No se recorrió todo el largo")
	require.False(b, iter.HasNext(), "El Iterator debe estar al final luego de recorrer")

	ok = true
	for i = 0; i < n; i++ {
		if valores[i] != n {
			ok = false
			break
		}
	}
	require.True(b, ok, "No se cambiaron todos los elementos")
}

func BenchmarkIterator(b *testing.B) {
	b.Log("Prueba de stress del Iterator del Diccionario. Prueba guardando distinta Size de elementos " +
		"(muy grandes) b.N elementos, Iteratelos todos sin problemas. Se ejecuta cada prueba b.N veces para generar " +
		"un benchmark")
	for _, n := range TAMS_VOLUMEN {
		b.Run(fmt.Sprintf("Prueba %d elementos", n), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				ejecutarPruebasVolumenIterator(b, n)
			}
		})
	}
}

func TestVolumenIteratorCorte(t *testing.T) {
	t.Log("Prueba de volumen de Iterator interno, para validar que siempre que se indique que se corte" +
		" la iteración con la función visitar, se corte")

	dic := ADTDictionary.CreateClosedHash[int, int]()

	/* Inserta 'n' parejas en el hash */
	for i := 0; i < 10000; i++ {
		dic.Put(i, i)
	}

	seguirEjecutando := true
	siguioEjecutandoCuandoNoDebia := false

	dic.Iterate(func(c int, v int) bool {
		if !seguirEjecutando {
			siguioEjecutandoCuandoNoDebia = true
			return false
		}
		if c%100 == 0 {
			seguirEjecutando = false
			return false
		}
		return true
	})

	require.False(t, seguirEjecutando, "Se tendría que haber encontrado un elemento que genere el corte")
	require.False(t, siguioEjecutandoCuandoNoDebia,
		"No debería haber seguido ejecutando si encontramos un elemento que hizo que la iteración corte")
}

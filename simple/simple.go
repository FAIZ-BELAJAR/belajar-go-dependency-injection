//go:build wireinject
// +build wireinject

package simple

import (
	"errors"

	"github.com/google/wire"

)

// Library Dependency Injection
// Banyak sekali library dependency injection di golang yang bisa kita gunakan
// Seperti
// https://github.com/google/wire
// https://github.com/uber-go/fx
// https://github.com/golobby/container
// dan lain lain

// Disini kita akan memilih yang paling populer yakni google/wire

// Google Wire
// Salah satu kenapa Google Wire menjadi pilihan, karena saat ini Google Wire adalah library paling populer untuk melakukan dependency injection di Go lang
// Selain itu, Google Wire merupakan library Dependency Injection yang berbasis compile, artinya kodenya akan di generate, bukan menggunakan reflection
// Hal ini membuat Google wire menjadi cepat, karena hasil kompilasinya adalah kode yang sudah di generate melakukan Dependency Injection, tanpa perlu menggunakan reflection lagi

// Menginstall Google Wire
// Google Wire membutuhkan aplikasi command line wire untuk melakukan auto generate kode Dependency injection ketika kita membuat kode
// Program ini perlu kita install manual di komputer kita dengan perintah:
// go install github.com/google/wire/cmd/wire@latest
// Secara otomatis akan ada file binary di $GOPATH/bin/wire
// Agar aplikasi command line wire tersebut bisa di akses, jangan lupa masukan ke $PATH sistem operasi kita, seperti yang pernah kita lakukan ketika belajar setting $PATH Go-Lang di kelas Go-Lang Dasar

// Provider
// Untuk melakukan Dependency Injection kita perlu buat dalam bentuk function constructor
// Dalam Google Wire, function constructor tersebut kita sebut dengan Provider
// Jadi sekarang anggap saja kita tidak akan menyebut function constructornya sebagai constructor namun Provider

type SimpleRepository struct {
	Error bool
}

type SimpleService struct {
	*SimpleRepository
}

// Ini adalah Contoh Provider
func newSimpleRepository() *SimpleRepository {
	return &SimpleRepository{}
}

// Ini adalah Contoh Provider
func newSimpleRepositoryWithParam(isError bool) *SimpleRepository {
	return &SimpleRepository{
		Error: isError,
	}
}

// Ini adalah Contoh Provider
func newSimpleService(repository *SimpleRepository) (*SimpleService, error) {
	if repository.Error {
		return nil, errors.New("Failed Create Service")
	}
	return &SimpleService{
		SimpleRepository: repository,
	}, nil
}

// Injector
// Setelah kita membuat provider, untuk nanti kita gunakan, selanjutnya kita perlu membuat Injector
// Injector sendiri adalah sebuah function constructor, namun isinya berupa konfigurasi yang kita beritahukan ke Google Wire
// Injector ini sendiri sebenarnya tidak akan digunakan oleh program kita, Injector ini adalah function yang akan digunakan oleh Google Wire, untuk melakukan auto generate kode Dependency Injection
// Khusus ketika membuat Injector, pada file nya kita perlu tambahkan komentar penanda :
// //go:build wireinject
// // +build wireinject
// Sebenarnya disarankan untuk membuat file khusus untuk file Injector di codebase kita seperti injector.go sendiri dan tag injector ditulis di paling atas file sebelum nama package
// Namun karena ini pembelajaran kita tetap akan melakukannya disini dengan unit test

// Ini adalah contoh kode function Injector
func InitializedService() (*SimpleService, error) {
	wire.Build(newSimpleRepository, newSimpleService)
	return nil, nil
}

// Dependency Injection
// Setelah kita membuat Injector dan Proider, selanjutnya yang perlu kita lakukan adalah menggunakan aplikasi command line Google Wire untuk melakukan auto generate kdoe Dependency Injection
// Kita bisa menggunakan perintah ini untuk melakukan auto generate kode dependency injection
// wire gen namapackage
// Secara otomatis aplikasi Google Wire akan mencari kode injector di package tersebut lalu membuat file wire_gen.go yang isinya adalah kode otomatis dependency injection
// atau jika gagal masuk saja langsung ke folder yang dimaksud
// lalu ketik
// wire
// maka akan otomatis menggenerate wire_gen.go

// Error
// Google Wire juga bisa mendeteksi jika terjadi error pada Provider kita
// Jika terdapat error, secara otomatis akan mengembalikan error ketika kita melakukan dependency injection
// Caranya sederhana, kita cukup di Provider return value kedua berupa error, dan di Injector nya juga perlu kita tambahkan return value kedua berupa error

// Injector Parameter
// Saat membuat Injector, kadang kita butuh parameter yang dinamis
// Dengan Google Wire, kita juga bisa mengirim parameter pada Injector yang akan di generate secara otomatis
// Secara Otomatis Jika ada provider yang membutuhkan data dengan tipe parameter yang sama, secara otomatis data di parameter akan digunakan

func InitializedServiceWithParam(isError bool) (*SimpleService, error) {
	wire.Build(newSimpleRepositoryWithParam, newSimpleService)
	return nil, nil
}

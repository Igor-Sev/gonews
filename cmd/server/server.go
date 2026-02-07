package main

import (
	"GoNews/pkg/api"
	"GoNews/pkg/storage"
	"GoNews/pkg/storage/memdb"
	"GoNews/pkg/storage/mongo"    // Добавляем импорт mongo
	"GoNews/pkg/storage/postgres" // Добавляем импорт postgres
	"log"
	"net/http"
)

// Сервер GoNews.
type server struct {
	db  storage.Interface
	api *api.API
}

func main() {
	// Создаём объект сервера.
	var srv server
	var err error

	// 1. БД в памяти (уже есть)
	db1 := memdb.New()

	// 2. Реляционная БД PostgreSQL.
	// Замените параметры подключения на ваши актуальные данные
	db2, err := postgres.New("postgres://postgres:2808@localhost:5432/posts")
	if err != nil {
		log.Fatal("Ошибка подключения к Postgres:", err)
	}

	// 3. Документная БД MongoDB.
	// Параметры: URL, Имя БД, Имя коллекции
	db3, err := mongo.New("mongodb://localhost:27017/", "gonews", "posts")
	if err != nil {
		log.Fatal("Ошибка подключения к Mongo:", err)
	}
	_, _, _ = db1, db2, db3
	srv.db = db2

	// ВЫБОР ХРАНИЛИЩА: просто присвойте srv.db нужную переменную (db1, db2 или db3)
	srv.db = db2 // Сейчас активен PostgreSQL

	// Инициализируем API и запускаем сервер
	srv.api = api.New(srv.db)

	log.Println("Сервер запущен на :8080")
	err = http.ListenAndServe(":8080", srv.api.Router())
	if err != nil {
		log.Fatal(err)
	}
}

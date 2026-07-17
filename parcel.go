package main

import (
	"database/sql"
	"fmt"
)

type ParcelStore struct {
	db *sql.DB
}

func NewParcelStore(db *sql.DB) ParcelStore {
	return ParcelStore{db: db}
}

func (s ParcelStore) Add(p Parcel) (int, error) {
	res, err := s.db.Exec(
		"INSERT INTO parcel (client, status, address, created_at) VALUES (?, ?, ?, ?)",
		p.Client, p.Status, p.Address, p.CreatedAt,
	) // Добавление строк
	if err != nil {
		return 0, fmt.Errorf("failed to add data: %w", err)
	} // проверяем ошибку
	id, err := res.LastInsertId() // возвращаем последний id
	if err != nil {
		return 0, fmt.Errorf("failed to get last insert id: %w", err)
	}
	return int(id), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	row := s.db.QueryRow("SELECT number, client, status, address, created_at FROM parcel WHERE number = ?", number) // получаем одну запись о посылке по номеру
	p := Parcel{}
	err := row.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt) // заполняем parsel полученными данными
	if err != nil {
		return p, fmt.Errorf("failed to get data: %w", err)
	}

	return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	rows, err := s.db.Query("SELECT number, client, status, address, created_at FROM parcel WHERE client = ?", client) // получаем все записи о посылках по клиенту
	if err != nil {
		return nil, fmt.Errorf("failed to get data: %w", err)
	}
	defer rows.Close() // закрываем строки

	var res []Parcel
	for rows.Next() { // проходимся по всем строкам
		var p Parcel
		err := rows.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt) // заполняем parcel полученными данными
		if err != nil {
			return nil, fmt.Errorf("failed to scan data: %w", err)
		}
		res = append(res, p) // добавляем parcel в результат
	}
	if err = rows.Err(); err != nil { // проверяем ошибку
		return nil, fmt.Errorf("failed to scan data: %w", err)
	}
	return res, nil
}

func (s ParcelStore) SetStatus(number int, status string) error {
	_, err := s.db.Exec("UPDATE parcel SET status = ? WHERE number = ?", status, number) // обновляем статус посылки
	if err != nil {
		return fmt.Errorf("failed to update data: %w", err)
	}
	return nil
}

func (s ParcelStore) SetAddress(number int, address string) error {
	_, err := s.db.Exec("UPDATE parcel SET address = ? WHERE number = ? AND status = ?", address, number, ParcelStatusRegistered) // обновляем адрес посылки, где статус registered
	if err != nil {
		return fmt.Errorf("failed to update data: %w", err)
	}
	return nil
}

func (s ParcelStore) Delete(number int) error {
	// реализуйте удаление строки из таблицы parcel
	// удалять строку можно только если значение статуса registered
	_, err := s.db.Exec("DELETE FROM parcel WHERE number = ? AND status = ?", number, ParcelStatusRegistered) // удаляем строку из таблицы parcel по номеру и статусу registered

	if err != nil {
		return fmt.Errorf("failed to delete data: %w", err)
	}

	return nil
}

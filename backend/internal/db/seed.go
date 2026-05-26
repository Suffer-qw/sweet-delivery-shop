package db

import (
	"database/sql"
	"log"

	"golang.org/x/crypto/bcrypt"
)

func seed(conn *sql.DB) error {
	var count int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	adminHash, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	userHash, _ := bcrypt.GenerateFromPassword([]byte("user123"), bcrypt.DefaultCost)

	_, err := conn.Exec(`
INSERT INTO users (username, password_hash, role, balance) VALUES
('admin', ?, 'admin', 10000),
('user', ?, 'user', 500)
`, string(adminHash), string(userHash))
	if err != nil {
		return err
	}

	products := []struct {
		name, desc, img string
		price           float64
		stock           int
	}{
		{"KitKat Japan Matcha", "Зелёный чай KitKat из Японии", "🍫", 450, 50},
		{"Haribo Goldbären", "Классические мишки Haribo, Германия", "🐻", 320, 80},
		{"Lindt Excellence 70%", "Швейцарский тёмный шоколад", "🍫", 580, 40},
		{"Oreo Thins Lemon", "Лимонные Oreo, США", "🍪", 390, 60},
		{"Meiji Meltykiss", "Тающий шоколад Meiji, Япония", "🍬", 720, 30},
		{"Toblerone White", "Белый Toblerone, Швейцария", "🔺", 650, 35},
	}

	for _, p := range products {
		_, err := conn.Exec(
			`INSERT INTO products (name, description, price, image_url, stock) VALUES (?, ?, ?, ?, ?)`,
			p.name, p.desc, p.price, p.img, p.stock,
		)
		if err != nil {
			return err
		}
	}
	log.Println("seed: созданы admin/user и каталог товаров")
	return nil
}

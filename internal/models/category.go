package internal

import "literary-lions/internal/db"

type Category struct {
    ID   int
    Name string
}

func GetAllCategories() ([]Category, error) {
    rows, err := db.DB.Query(`SELECT id, name FROM categories ORDER BY name`)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var categories []Category
    for rows.Next() {
        var c Category
        err = rows.Scan(&c.ID, &c.Name)
        if err != nil {
            return nil, err
        }
        categories = append(categories, c)
    }
    return categories, nil
}

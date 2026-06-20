package database

import (
	"database/sql"
	"errors"
	"log"

	"gomod.cblgh.org/cerca/crypto"
	"gomod.cblgh.org/cerca/util/eout"
)

func (d DB) RauthyGetUserId(prefUsername string, autocreate bool) (int, error) {
	ed := eout.Describe("RauthyGetUserId")
	stmt := `SELECT id FROM users where name = ?`
	var userid int
	err := d.db.QueryRow(stmt, prefUsername).Scan(&userid)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) && autocreate {
			passwordHash, err := crypto.HashPassword(crypto.GeneratePassword())
			userid, err = d.CreateUser(prefUsername, passwordHash)
			if err != nil {
				log.Fatalln(ed.Eout(err, "create %s", prefUsername))
			}
			return userid, nil
		}
		return -1, ed.Eout(err, "get user id")
	}
	return userid, nil
}

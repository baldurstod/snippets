package a

import "database/sql"

var shopDb *sql.DB

func insertCompositeType() {
	shopDb.Exec(`INSERT INTO users (id, username, password, display_name, email_verified, address, currency, orders, favorites, cart, date_created, date_updated)
						VALUES ($1, $2, $3, $4, $5, ROW($6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19), $20, $21, $22, $23, $24, $25)`,
	/* Params
	user.ID,
	user.Username,
	user.Password,
	user.DisplayName,
	user.EmailVerified,
	user.Address.FirstName,
	user.Address.LastName,
	user.Address.Organization,
	user.Address.Address1,
	user.Address.Address2,
	user.Address.City,
	user.Address.StateCode,
	user.Address.StateName,
	user.Address.CountryCode,
	user.Address.CountryName,
	user.Address.PostalCode,
	user.Address.Phone,
	user.Address.Email,
	user.Address.TaxNumber,
	user.Currency,
	orders,
	favorites,
	user.Cart,
	user.DateCreated,
	user.DateUpdated,
	*/
	)
}

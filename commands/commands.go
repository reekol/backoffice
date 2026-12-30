package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
	&ProvisionAdmin{},
	&SyncCurrencies{},
	&FetchCurrencyRates{},
	&UpdateInvoiceStatuses{},
	&Inspire{},
}

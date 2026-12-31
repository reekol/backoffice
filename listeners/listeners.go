package listeners

import (
	laravel "go.laravel.com"
)

var All = []laravel.Listener{
	laravel.Listen(HandleExample),
	laravel.Listen(OnRequestCreate),
	laravel.Listen(OnRequestUpdate),
	laravel.Listen(OnRequestDelete),
	laravel.Listen(OnUserCreated),
	laravel.Listen(OnUserUpdated),
	laravel.Listen(OnUserDeleted),
	laravel.Listen(OnGroupCreated),
	laravel.Listen(OnGroupUpdated),
	laravel.Listen(OnGroupDeleted),
	laravel.Listen(OnStatsCreated),
	laravel.Listen(OnStatsUpdated),
	laravel.Listen(OnStatsDeleted),
	laravel.Listen(OnInvoiceCreated),
	laravel.Listen(OnInvoiceUpdated),
	laravel.Listen(OnIntegrationCreated),
	laravel.Listen(OnIntegrationUpdated),
	laravel.Listen(OnIntegrationDeleted),
	laravel.Listen(OnEndpointCreated),
	laravel.Listen(OnEndpointUpdated),
	laravel.Listen(OnEndpointDeleted),
	laravel.Listen(OnAdminRecordChanged),
}

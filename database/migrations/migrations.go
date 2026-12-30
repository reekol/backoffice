package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "20261227000000_create_access_control_tables", Run: createAccessControlTables},
	{Name: "20261227010000_create_requests_table", Run: createRequestsTable},
	{Name: "20261227020000_add_role_permissions", Run: addRolePermissions},
	{Name: "20261227030000_add_request_type", Run: addRequestType},
	{Name: "20261227040000_add_request_status", Run: addRequestStatus},
	{Name: "20261227050000_create_stats_table", Run: createStatsTable},
	{Name: "20261227060000_add_request_engine_id", Run: addRequestEngineID},
	{Name: "20261227070000_create_integrations_and_endpoints", Run: createIntegrationsAndEndpoints},
	{Name: "20261227080000_add_request_endpoint_crc32", Run: addRequestEndpointCRC32},
	{Name: "20261227090000_add_endpoint_crc32", Run: addEndpointCRC32},
	{Name: "20261227100000_add_unique_endpoint_crc32_and_url", Run: addUniqueEndpointCRC32AndURL},
	{Name: "20261227110000_add_request_integration_id", Run: addRequestIntegrationID},
	{Name: "20261228100000_add_unique_stats_name", Run: addUniqueStatsName},
	{Name: "20261228130000_add_integration_hold", Run: addIntegrationHold},
	{Name: "20261228140000_add_request_session_and_engine_ulid", Run: addRequestSessionAndEngineULID},
	{Name: "20261228150000_create_game_catalog_table", Run: createGameCatalogTable},
	{Name: "20261228160000_add_game_catalog_config_metadata", Run: addGameCatalogConfigMetadata},
	{Name: "20261228170000_add_game_catalog_public_id", Run: addGameCatalogPublicID},
	{Name: "20261229100000_add_request_endpoint_id", Run: addRequestEndpointID},
	{Name: "20261230100000_add_request_endpoint_accessible", Run: addRequestEndpointAccessible},
	{Name: "20261230110000_create_currencies_table", Run: createCurrenciesTable},
	{Name: "20261230120000_fix_currencies_unique_key", Run: fixCurrenciesUniqueKey},
	{Name: "20261230130000_add_currency_conversion_fields", Run: addCurrencyConversionFields},
	{Name: "20261230140000_create_settings_table", Run: createSettingsTable},
}

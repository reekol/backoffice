package panel

import (
	"fmt"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
)

// syncIntegrationInvoices materializes one lightweight invoice identity per
// integration/month found in Stats. Monetary values remain exclusively in Stats.
func syncIntegrationInvoices(r *web.Request, integrationID int64) error {
	integration, err := db.Table("integrations").WhereEq("id", integrationID).First[models.Integration](r)
	if err != nil { return err }
	stats, err := db.Table("stats").WhereEq("integration_id", integrationID).Get[models.Stats](r)
	if err != nil { return err }
	months := map[string]bool{}
	prefix := "stats." + integration.Name + "."
	for _, stat := range stats {
		if !strings.HasPrefix(stat.Name, prefix) { continue }
		parts := strings.Split(strings.TrimPrefix(stat.Name, prefix), ".")
		if len(parts)!=3 || parts[1]!="eur" || parts[2]!="ggr" { continue }
		if _,err:=time.Parse("2006-01",parts[0]); err!=nil { continue }
		months[parts[0]]=true
	}
	now:=time.Now().UTC()
	for month:=range months {
		status:="Proforma"
		if month < now.Format("2006-01") { status="Unpaid" }
		exists,err:=db.Table("invoice_payments").WhereEq("integration_id",integrationID).WhereEq("month",month).Exists(r)
		if err!=nil { return err }
		if exists {
			_,err=db.Table("invoice_payments").WhereEq("integration_id",integrationID).WhereEq("month",month).Update(r,db.Values{"status":status,"updated_at":now})
		} else {
			_,err=db.Table("invoice_payments").Insert(r,db.Values{"integration_id":integrationID,"month":month,"status":status,"created_at":now,"updated_at":now})
		}
		if err!=nil { return fmt.Errorf("sync invoice %s for integration %d: %w",month,integrationID,err) }
	}
	return nil
}

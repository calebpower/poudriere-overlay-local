FindAndCount applied no LIMIT when the page number was absent: GetPage()
returns the raw 0 and the guard required page >= 1, so every API list that
used FindAndCount (actions/tasks among them) returned the WHOLE table for a
request that only gave limit=. Find[T] a few lines above already defaults
page to 1; this makes FindAndCount do the same. Measured on forge-01,
2026-12-24: /api/v1/repos/<o>/<r>/actions/tasks?limit=1 returned 1,145
entries in 6.7 s and 17,185 SQL statements; with page=1, 1 entry in 18 ms.
Still present on the forgejo main branch at the time of writing.

--- models/db/list.go.orig
+++ models/db/list.go
@@ -186,7 +186,10 @@
 func FindAndCount[T any](ctx context.Context, opts FindOptions) ([]*T, int64, error) {
 	sess := GetEngine(ctx).Where(opts.ToConds())
 	page, pageSize := opts.GetPage(), opts.GetPageSize()
-	if !opts.IsListAll() && pageSize > 0 && page >= 1 {
+	if !opts.IsListAll() && pageSize > 0 {
+		if page < 1 {
+			page = 1
+		}
 		sess.Limit(pageSize, (page-1)*pageSize)
 	}
 	if joinOpt, ok := opts.(FindOptionsJoin); ok {

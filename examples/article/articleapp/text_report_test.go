package articleapp_test

import (
	"testing"

	"github.com/progresshans/godj/examples/article/models"
	"github.com/progresshans/godj/orm"
)

func TestArticleTitleReportPreservesOriginal(t *testing.T) {
	ctx, backend, repository := openArticleRepository(t, "article-title-report")
	const original = "  Go 한  "
	article, err := models.ArticleObjects.Create(ctx, backend, models.NewArticleCreate(original))
	if err != nil {
		t.Fatal(err)
	}
	title := orm.Text(orm.F(models.ArticleFields.Title)).Trim()
	source := models.ArticleObjects.Using(backend).Filter(models.ArticleFields.ID.Exact(article.ID))
	type titleSummary struct {
		key    orm.Optional[string]
		length orm.Optional[int64]
	}
	rows, err := orm.SelectInto(ctx, source, orm.Project2(title.Lower(), title.Length(),
		func(key orm.Optional[string], length orm.Optional[int64]) titleSummary {
			return titleSummary{key, length}
		}))
	if err != nil || len(rows) != 1 {
		t.Fatalf("title report: %v, %v", rows, err)
	}
	key, hasKey := rows[0].key.Get()
	width, hasWidth := rows[0].length.Get()
	if !hasKey || !hasWidth || key != "go 한" || width != 4 {
		t.Fatalf("derived title %q, length %d", key, width)
	}
	stored, found, err := repository.Get(ctx, article.ID)
	if err != nil || !found || stored.Title != original {
		t.Fatalf("stored title %q, found %t: %v", stored.Title, found, err)
	}
}

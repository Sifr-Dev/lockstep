<div dir="rtl" align="right">

# التحقق

[English](../verification.md) | **العربية**

## البيئة

عملت البوابات أدناه بـ `go1.27.4` على `linux/amd64`. وتعلن الوحدة `go 1.26.3`، فتكون تلك النسخة هي أقل سلسلة أدوات مدعومة.

## البوابات

التنسيق والفحص والبناء لا ينتجون شيئاً عند النجاح.

```console
$ gofmt -l .
$ go vet ./...
$ go build ./...
```

تعمل الاختبارات بترتيب مخلوط، ثم مرة أخرى مع كاشف التسابق:

```console
$ go test -shuffle=on -count=1 ./...
ok  	github.com/Sifr-Dev/lockstep	0.027s
ok  	github.com/Sifr-Dev/lockstep/api/tasks	0.006s
ok  	github.com/Sifr-Dev/lockstep/internal/cli	0.005s
ok  	github.com/Sifr-Dev/lockstep/internal/task	0.003s

$ go test -race -count=1 ./...
ok  	github.com/Sifr-Dev/lockstep	1.039s
ok  	github.com/Sifr-Dev/lockstep/api/tasks	1.022s
ok  	github.com/Sifr-Dev/lockstep/internal/cli	1.015s
ok  	github.com/Sifr-Dev/lockstep/internal/task	1.014s
```

تغطية العبارات:

```console
$ go test -cover -count=1 ./...
ok  	github.com/Sifr-Dev/lockstep	0.026s	coverage: 70.9% of statements
ok  	github.com/Sifr-Dev/lockstep/api/tasks	0.006s	coverage: 86.0% of statements
ok  	github.com/Sifr-Dev/lockstep/internal/cli	0.005s	coverage: 89.0% of statements
ok  	github.com/Sifr-Dev/lockstep/internal/task	0.004s	coverage: 94.2% of statements
```

بوابة سير العمل التي تبقي التكامل المستمر موصولاً بالفرع الافتراضي:

```console
$ python3 .github/scripts/check-push-branches.py origin
push trigger ['main'] covers default branch 'main'
```

مسار التثبيت يُحل من الوحدة العامة:

```console
$ go install github.com/Sifr-Dev/lockstep@latest
go: downloading github.com/Sifr-Dev/lockstep v0.1.0
```

## أعداد الاختبارات

توجد 33 دالة اختبار عليا، تتوسع إلى 45 تشغيلاً مع الاختبارات الفرعية.

| الحزمة | الاختبارات العليا | التغطية |
|---|---|---|
| `github.com/Sifr-Dev/lockstep` | 9 | 70.9% |
| `github.com/Sifr-Dev/lockstep/api/tasks` | 11 | 86.0% |
| `github.com/Sifr-Dev/lockstep/internal/cli` | 5 | 89.0% |
| `github.com/Sifr-Dev/lockstep/internal/task` | 8 | 94.2% |

تغطي `internal/task` الإضافة والقائمة والجلب والتبديل والإكمال والحذف وحدود العنوان والإضافات المتزامنة تحت `RWMutex`. وتغطي `internal/cli` تحليل الأوامر ومسارات الخطأ التي تبقي الجلسة مفتوحة وإلغاء السياق والحالة المشتركة مع معالج HTTP. وتغطي `api/tasks` مسار العنصر وأغلفة JSON وكل رمز خطأ وقاعدة نوع الوسيط وحد الجسم وقيود الطرق. وتغطي حزمة الجذر ربط سطر الأوامر والواجهة البرمجية والحالة المشتركة بين الواجهتين والإغلاق وفحوص بيانات الوحدة وتأكيدات التوثيق.

يجرّب اختباران التزامن مباشرة:

- `TestManagerSupportsConcurrentAdds` يشغّل 100 goroutine على `Add` ويؤكد أن كل معرّف فريد.
- `TestHandlerCreatesTasksConcurrently` يشغّل 50 إنشاء HTTP متزامناً ويؤكد فرادة المعرّفات عبر المعالج.

وكلاهما ينجح تحت `go test -race`.

## تأكيدات التوثيق

يقرأ `documentation_test.go` الملفين `README.md` و`README.ar.md` ويفشل إذا توقف أي منهما عن تسمية جدول المسارات أو غلاف الخطأ أو النطاق في الذاكرة أو غياب المصادقة أو الأصل نفسه الافتراضي أو حد الجسم 64 KiB أو الترخيص. ويفشل أيضاً إذا علّم أي منهما صيغة سلسلة الاستعلام المتقاعدة `/api/tasks?id=`، وإذا توقف README عن الإشارة إلى أصل اللافتة.

## الفحوص الحية

يرفض الخادم الجاري صيغة سلسلة الاستعلام ويعيد غلاف الخطأ المنظم لكل فشل:

```console
$ curl -si -X PATCH 'http://127.0.0.1:38417/api/tasks?id=1' | head -1
HTTP/1.1 405 Method Not Allowed

$ curl -s http://127.0.0.1:38417/api/tasks/nope
{"error":{"code":"invalid_id","message":"task ID must be a positive integer"}}

$ curl -s http://127.0.0.1:38417/nope
{"error":{"code":"route_not_found","message":"route not found"}}
```

تتشارك الطرفية والواجهة البرمجية مديراً واحداً في وضع `--http` فقط. وفي ذلك الوضع تظهر مهمة أُنشئت بـ `POST /api/tasks` في أمر `list` التالي في الطرفية:

```console
$ curl -s -X POST http://127.0.0.1:38418/api/tasks -H 'Content-Type: application/json' -d '{"title":"Created over HTTP"}'
{"task":{"id":1,"title":"Created over HTTP","status":"pending"}}
```

```console
list
1	pending	Created over HTTP
```

</div>

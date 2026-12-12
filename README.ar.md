<div align="center">

<p align="center"><img src="assets/brand/product.svg" alt="lockstep" width="64" height="64"></p>

# lockstep

```text
█      ███   ████ █   █  ████ █████ █████ ████
█     █   █ █     █  █  █       █   █     █   █
█     █   █ █     ███    ███    █   ████  ████
█     █   █ █     █  █      █   █   █     █
█████  ███   ████ █   █ ████    █   █████ █
```

**مدير مهام آمن التزامن في الذاكرة، بواجهة طرفية تفاعلية وواجهة HTTP بصيغة JSON.**

</div>

<p align="center">
  <strong>العربية</strong> · <a href="README.md">English</a>
</p>

<div dir="rtl" align="right">

يحتفظ lockstep بقائمة مهام واحدة داخل عملية واحدة، ويعرضها عبر واجهتين: طرفية
تفاعلية وواجهة HTTP بصيغة JSON. صُمم للمطوّر الذي يريد قائمة مهام سريعة في
الصدفة ونقطة HTTP صغيرة في الملف التنفيذي نفسه، من دون تشغيل قاعدة بيانات.

تتعامل الواجهتان مع مدير `task.Manager` نفسه. في وضع `--http` تقرأ الطرفية
والواجهة المخزن نفسه وتكتبان فيه، فتظهر المهمة التي أُنشئت عبر HTTP في أول
أمر `list`، والعكس صحيح. ويحمي كل تعديل قفل `sync.RWMutex` واحد، ما يجعل المدير
آمنًا لطلبات HTTP المتزامنة وأوامر الطرفية داخل العملية نفسها.

الحالة في الذاكرة فقط. عند خروج العملية تختفي كل المهام.

## التثبيت

يتطلب Go 1.26.3 أو أحدث.

```sh
go install github.com/Sifr-Dev/lockstep@latest
```

يكتب `go install` الملف التنفيذي في `$(go env GOBIN)`، وهو افتراضيًا
`$(go env GOPATH)/bin`. أضف هذا المجلد إلى `PATH` إن لم يكن موجودًا.

اسم الوحدة والملف التنفيذي كلاهما `lockstep`.

## البدء السريع

شغّل خادم HTTP:

```console
$ lockstep serve --addr 127.0.0.1:38417
HTTP API listening on http://127.0.0.1:38417
```

أنشئ مهمة واقرأ القائمة من طرفية ثانية:

```console
$ curl -si http://127.0.0.1:38417/api/tasks -H 'Content-Type: application/json' -d '{"title":"Write the integration test"}'
HTTP/1.1 201 Created
Cache-Control: no-store
Content-Type: application/json; charset=utf-8
Location: /api/tasks/1
Date: Wed, 02 Dec 2026 04:53:29 GMT
Content-Length: 73

{"task":{"id":1,"title":"Write the integration test","status":"pending"}}

$ curl -s http://127.0.0.1:38417/api/tasks
{"tasks":[{"id":1,"title":"Write the integration test","status":"pending"}]}

$ curl -s http://127.0.0.1:38417/api/tasks/1
{"task":{"id":1,"title":"Write the integration test","status":"pending"}}
```

استخدم الطرفية التفاعلية من طرفية ثالثة. هذه عملية منفصلة، فلديها مدير فارغ
خاص بها:

```console
$ printf 'add Write the test\nlist\ndone 1\nlist\nquit\n' | lockstep
SIFR task manager // in-memory session
Commands:
  add <title>  create a pending task
  list          list tasks and status
  done <id>     mark a task as done
  delete <id>   remove a task
  help          show this help
  quit          leave the CLI
added task 1
1	pending	Write the test
task 1 marked done
1	done	Write the test
```

الأمر الخاطئ يطبع خطأً وتستمر الجلسة:

```console
$ printf 'add\nbogus\nquit\n' | lockstep
SIFR task manager // in-memory session
Commands:
  add <title>  create a pending task
  list          list tasks and status
  done <id>     mark a task as done
  delete <id>   remove a task
  help          show this help
  quit          leave the CLI
error: title must contain between 1 and 200 printable characters
error: unknown command "bogus"
```

### عملية واحدة، واجهتان

يشغّل `--http` الطرفية والواجهة على المدير نفسه. ابدأه:

```console
$ lockstep --http --addr 127.0.0.1:38418
HTTP API listening on http://127.0.0.1:38418
SIFR task manager // in-memory session
Commands:
  add <title>  create a pending task
  list          list tasks and status
  done <id>     mark a task as done
  delete <id>   remove a task
  help          show this help
  quit          leave the CLI
```

أنشئ مهمة عبر HTTP من طرفية أخرى:

```console
$ curl -s -X POST http://127.0.0.1:38418/api/tasks -H 'Content-Type: application/json' -d '{"title":"Created over HTTP"}'
{"task":{"id":1,"title":"Created over HTTP","status":"pending"}}

$ curl -s http://127.0.0.1:38418/api/tasks
{"tasks":[{"id":1,"title":"Created over HTTP","status":"pending"}]}
```

في الطرفية الأولى، ترى الواجهة المهمة نفسها:

```console
list
1	pending	Created over HTTP
quit
```

## أوامر الطرفية

| الأمر | الأثر |
|---|---|
| `add <title>` | ينشئ مهمة بحالة pending ويطبع معرّفها. |
| `list` | يطبع المعرّف والحالة والعنوان لكل مهمة، سطرًا لكل مهمة. |
| `done <id>` | يعلّم المهمة كمنجزة. تكرار الأمر يبقيها منجزة. |
| `delete <id>` | يحذف المهمة. |
| `help` | يطبع قائمة الأوامر. |
| `quit` و`exit` | يخرج من الواجهة. نهاية الإدخال تخرج أيضًا. |

الأوامر غير حساسة لحالة الأحرف. الكلمة الأولى تختار الأمر وبقية السطر عنوان
لأمر `add`، فيجوز أن يحتوي العنوان على مسافات. المعرّفات أعداد صحيحة موجبة.

## واجهة HTTP

للواجهة مسارا مورد، وتعيد JSON في كل استجابة عدا `204 No Content`.

شكل المهمة:

```json
{"id":1,"title":"Write the integration test","status":"pending"}
```

`id` عدد صحيح موجب يُسند عند الإنشاء. و`title` نص بين 1 و200 محرف قابل
للطباعة. و`status` إما `pending` أو `done`.

### المسارات

| الطريقة | المسار | النجاح | الجسم |
|---|---|---|---|
| `GET` | `/api/tasks` | 200 | `{"tasks":[task, ...]}` |
| `POST` | `/api/tasks` | 201 مع `Location: /api/tasks/{id}` | `{"task":task}` |
| `GET` | `/api/tasks/{id}` | 200 | `{"task":task}` |
| `PATCH` | `/api/tasks/{id}` | 200 | `{"task":task}` مع تبديل الحالة |
| `DELETE` | `/api/tasks/{id}` | 204 | فارغ |

القائمة الفارغة `{"tasks":[]}`. ولا يأخذ `PATCH` جسم طلب. ولا يعيد `DELETE`
جسمًا. وتكرار `PATCH` يعيد الحالة إلى ما كانت عليه، فهو ليس آمنًا للتكرار. ولا
يوجد مسار يضبط الحالة مباشرة.

الطريقة خارج الجدول تعيد `405 Method Not Allowed` مع ترويسة `Allow` تسمّي
الطرق المقبولة على المسار. والمسار خارج الجدول، بما في ذلك شرطة مائلة زائدة مثل
`/api/tasks/`، يعيد `404 Not Found` بالرمز `route_not_found`. أما `HEAD`
و`OPTIONS` فتعيدان `405`، لأن المسجّل هو طرق الجدول فقط.

### الأخطاء

كل خطأ يستخدم المغلّف نفسه:

```json
{"error":{"code":"task_not_found","message":"task not found"}}
```

| الحالة | الرمز | السبب |
|---|---|---|
| 400 | `invalid_title` | العنوان فارغ أو يحتوي محرفًا غير قابل للطباعة أو يتجاوز 200 محرف. |
| 400 | `invalid_json` | الجسم ليس كائن JSON واحدًا، أو يحتوي حقلًا غير معروف، أو صيغته تالفة. |
| 400 | `invalid_id` | معرّف المسار ليس عددًا صحيحًا موجبًا. |
| 404 | `task_not_found` | لا توجد مهمة بالمعرّف المطلوب. |
| 404 | `route_not_found` | المسار ليس جزءًا من الواجهة. |
| 405 | `method_not_allowed` | الطريقة غير مسموحة على المسار. |
| 413 | `request_too_large` | الجسم يتجاوز 64 كيبيبايت. |
| 415 | `unsupported_media_type` | طلب إنشاء بنوع وسائط غير `application/json`. |
| 500 | `internal_error` | فشل استدعاء المدير أو ترميز الاستجابة. |

استجابات حقيقية من الخادم قيد التشغيل:

```console
$ curl -si http://127.0.0.1:38417/api/tasks -d '{"title":"x"}' | head -1
HTTP/1.1 415 Unsupported Media Type
$ curl -si -X PUT http://127.0.0.1:38417/api/tasks | head -1
HTTP/1.1 405 Method Not Allowed
$ curl -s -X POST http://127.0.0.1:38417/api/tasks -H 'Content-Type: application/json' -d '{bad'
{"error":{"code":"invalid_json","message":"request body must be a JSON object with a title field"}}
$ curl -s http://127.0.0.1:38417/nope
{"error":{"code":"route_not_found","message":"route not found"}}
$ curl -s http://127.0.0.1:38417/api/tasks/nope
{"error":{"code":"invalid_id","message":"task ID must be a positive integer"}}
```

### قواعد الطلب

- طلب الإنشاء يجب أن يستخدم `application/json`. وتُقبل المعاملات مثل
  `; charset=utf-8`، ولا يُقبل أي نوع وسائط آخر.
- جسم الطلب 64 كيبيبايت كحد أقصى. والجسم الأكبر يعيد 413، سواء وصل الحجم في
  `Content-Length` أو في تدفّق.
- جسم الإنشاء كائن JSON واحد بحقل واحد هو `title`. الحقول غير المعروفة وقيمة
  JSON ثانية يُرفضان بالحالة 400.
- يُقصّ العنوان من الفراغات قبل التحقق. ويجب أن يحتوي بين 1 و200 محرف قابل
  للطباعة بعد القصّ.
- لا يقرأ `PATCH` و`DELETE` أي جسم.

### ترويسات الاستجابة

تحمل استجابات JSON الترويستين
`Content-Type: application/json; charset=utf-8` و`Cache-Control: no-store`.
ويضيف `POST` ترويسة `Location`. ويعيد `DELETE` الحالة 204 من دون جسم.

## ما لا يُنفّذه

- لا حفظ على القرص. لا قاعدة بيانات ولا ملف ولا سجل إلحاقي ولا لقطة ولا مسار
  استعادة، فتضيع كل المهام عند الخروج.
- لا دعم لعدة مستخدمين. لا حسابات ولا جلسات ولا صلاحيات ولا قوائم لكل مستخدم،
  ولا مصادقة على الواجهة.
- لا تنسيق بين العمليات. كل عملية لها مديرها المستقل، والاسم لا يعني غير ذلك.
- لا `PUT` ولا جسم `PATCH` يضبط الحالة. التغيير الوحيد للحالة عبر HTTP هو
  التبديل.
- لا تصفية ولا بحث ولا ترتيب ولا ترقيم صفحات على `GET /api/tasks`.
- لا حقول للمهمة غير `id` و`title` و`status`: لا وصف ولا أولوية ولا تاريخ
  استحقاق ولا وسوم ولا مسؤول ولا ملاحظات.
- لا TLS ولا ترويسات CORS ولا تحديد معدّل ولا نقطة فحص صحة ولا مقاييس.
- لا وضع إخراج `--json` في الطرفية.
- لا مسارات جماعية ولا طلبات شرطية (`ETag` و`If-Match`) ولا مفاتيح تكرار.

القائمة الكاملة للحدود التشغيلية في [docs/limits.md](docs/limits.md).

## الحالة وحدود الأمان

- **في الذاكرة فقط.** الحالة خاصة بالعملية وتُصفَّر عند إعادة تشغيلها.
- **المشاركة داخل العملية.** تتشارك الطرفية وHTTP الحالة فقط حين يمنحهما
  `--http` نسخة المدير نفسها. والعمليات المنفصلة لا تتشارك الذاكرة.
- **لا مصادقة ولا تخويل.** شغّله على جهاز محلي أو موثوق لعامل واحد، لا كخدمة
  عامة.
- **من الأصل نفسه افتراضيًا.** لا تُرسَل ترويسات CORS واسعة، وطلبات preflight
  لا تُمنح.
- **لا سجل دائم.** لا يوجد أثر تدقيق، وحذف المهمة فوري.

## التوثيق

- [docs/architecture.md](docs/architecture.md): ربط العملية ونموذج القفل والتخزين
  وطبقتي الواجهة.
- [docs/verification.md](docs/verification.md): البوابات وعدد الاختبارات ونتيجة
  كاشف السباقات.
- [docs/limits.md](docs/limits.md): ما لا يغطيه التصميم.
- [docs/ar/architecture.md](docs/ar/architecture.md): الوثائق الثلاث نفسها
  بالعربية.

## الاختبار

```sh
gofmt -l .
go vet ./...
go test -shuffle=on -count=1 ./...
go test -race -count=1 ./...
go build ./...
```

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

33 اختبار Go في المستوى الأعلى، و45 مع الاختبارات الفرعية، تنجح بترتيب عشوائي
ومرة أخرى مع كاشف السباقات. وتشمل الحزمة 50 طلب إنشاء متزامنًا عبر HTTP ومديرًا
مشتركًا بين الطرفية والواجهة. ويُبقي `documentation_test.go` هذا الملف وملف
`README.md` مرتبطين بجدول المسارات وشكل الخطأ، فلا ينفصل التوثيق عن الواجهة
بصمت.

<p align="center"><picture><source media="(prefers-color-scheme: light)" srcset="assets/brand/lockup-horizontal-light.svg"><img src="assets/brand/lockup-horizontal-dark.svg" alt="Sifr" width="240"></picture><br><sub><a href="https://sifr.is-a.dev/p/lockstep/">lockstep</a> · part of <a href="https://sifr.is-a.dev">Sifr</a> · <a href="assets/brand/README.md">Brand assets</a></sub></p>

## الترخيص

MIT، انظر [LICENSE](LICENSE). حقوق النشر (c) 2026 Mohamed Salahy.

</div>

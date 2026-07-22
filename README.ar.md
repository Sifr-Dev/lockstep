<div align="center">

<img src="assets/banner.svg" alt="lockstep — مدير مهام وواجهة HTTP" width="100%">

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

قائمة مهام صغيرة تستخدمها من الطرفية أو عبر HTTP. كلاهما يستخدم القائمة نفسها في
الذاكرة، فما تضيفه في أحدهما يظهر في الآخر إذا عملا في العملية نفسها. ولا يُحفظ
شيء، فتضيع كل المهام عند إعادة التشغيل.

الاسم يوحي بالتنسيق بين عمليات مختلفة، لكن الشيفرة لا تفعل ذلك: نسخة مدير واحدة
داخل عملية واحدة هي كل القصة.

## التثبيت

```sh
git clone https://github.com/Sifr-Dev/lockstep.git
cd lockstep
go build ./...
go run .
```

اسم الوحدة والملف التنفيذي `lockstep`.

## شغّله

```sh
go run .                                   # الطرفية فقط
go run . --http --addr 127.0.0.1:8080      # الطرفية وHTTP على القائمة نفسها
go run . serve --addr 127.0.0.1:8080       # HTTP فقط
```

```console
$ printf 'add Write the test\nlist\ndone 1\nlist\nquit\n' | go run .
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
$ printf 'add\nbogus\nquit\n' | go run .
error: title must contain between 1 and 200 printable characters
error: unknown command "bogus"
```

## أوامر الطرفية

`add <العنوان>` و`list` و`done <id>` و`delete <id>` و`help` و`quit`.

## واجهة HTTP

المسار القياسي للعنصر هو `/api/tasks/{id}`:

| الطريقة | المسار | النجاح |
|---|---|---|
| GET | `/api/tasks` | 200 |
| POST | `/api/tasks` | 201 مع `Location` |
| GET | `/api/tasks/{id}` | 200 |
| PATCH | `/api/tasks/{id}` | 200، يبدّل بين pending وdone |
| DELETE | `/api/tasks/{id}` | 204 |

الصيغة القديمة `PATCH /api/tasks?id=N` ليست جزءًا من هذا العقد.

```console
$ curl -si http://127.0.0.1:8080/api/tasks -H 'Content-Type: application/json' -d '{"title":"Write the integration test"}'
HTTP/1.1 201 Created
Cache-Control: no-store
Content-Type: application/json; charset=utf-8
Location: /api/tasks/1
Content-Length: 73

{"task":{"id":1,"title":"Write the integration test","status":"pending"}}

$ curl -s http://127.0.0.1:8080/api/tasks
{"tasks":[{"id":1,"title":"Write the integration test","status":"pending"}]}

$ curl -si -X PATCH http://127.0.0.1:8080/api/tasks/1 | head -1
HTTP/1.1 200 OK
$ curl -s http://127.0.0.1:8080/api/tasks/1
{"task":{"id":1,"title":"Write the integration test","status":"done"}}

$ curl -si -X DELETE http://127.0.0.1:8080/api/tasks/1 | head -1
HTTP/1.1 204 No Content
$ curl -s http://127.0.0.1:8080/api/tasks/1
{"error":{"code":"task_not_found","message":"task not found"}}
```

تعود الأخطاء بصيغة JSON برمز من هذه: `invalid_json` و`invalid_title` و`invalid_id`
و`task_not_found` و`route_not_found` و`method_not_allowed` و`request_too_large`
و`unsupported_media_type`.

```console
$ curl -si http://127.0.0.1:8080/api/tasks -d '{"title":"x"}' | head -1
HTTP/1.1 415 Unsupported Media Type
$ curl -si -X PUT http://127.0.0.1:8080/api/tasks | head -1
HTTP/1.1 405 Method Not Allowed
$ curl -s http://127.0.0.1:8080/nope
{"error":{"code":"route_not_found","message":"route not found"}}
```

القواعد: يُقصّ العنوان من الفراغات ولا يزيد عن 200 حرف قابل للطباعة. وحجم الجسم
64 كيبيبايت كحد أقصى. ويجب أن يكون طلب الإنشاء بصيغة `application/json`.

## الحالة وحدود الأمان

- **في الذاكرة فقط.** الحالة خاصة بالعملية وتُصفَّر عند إعادة تشغيلها.
- **المشاركة داخل العملية.** تتشارك الطرفية وHTTP الحالة فقط إن استخدمتا نسخة
  المدير نفسها، وهو ما يوفره `--http`. والعمليات المنفصلة لا تتشارك الذاكرة.
- **لا مصادقة ولا تخويل.** استخدمه على جهاز محلي أو موثوق لعامل واحد، لا كخدمة
  عامة.
- **من الأصل نفسه افتراضيًا.** لا تُرسَل ترويسات CORS واسعة، وطلبات preflight لا
  تُمنح.
- **لا سجل دائم.** لا قاعدة بيانات ولا ملف ولا سجل إلحاقي ولا مسار استعادة.

## الحدود

- لا حفظ ولا تصدير.
- لا مستخدمون ولا صلاحيات ولا سجل.
- `PATCH` يبدّل الحالة ولا يضبطها. أمر `done` في الطرفية آمن للتكرار أما تبديل
  الواجهة فلا.
- تبدأ المعرّفات من 1 عند كل تشغيل.
- لا ترقيم صفحات ولا تصفية للقائمة.
- لا TLS. يستمع على loopback افتراضيًا، فضع وكيلًا عكسيًا أمامه قبل إتاحته.

## ما لا يفعله

- لا مخزن دائم ولا مسار ترحيل.
- لا تسجيل دخول ولا قوائم لكل مستخدم.
- لا `PUT` لضبط الحالة ولا تصفية ولا ترقيم على مسار القائمة.
- لا إخراج `--json` في الطرفية.
- لا صورة حاوية ولا ملف systemd.
- لا تنسيق بين العمليات، رغم الاسم.

## الاختبار

```sh
gofmt -l .
go vet ./...
go test -shuffle=on -count=1 ./...
go test -race -count=1 ./...
go build ./...
python3 .github/scripts/check-push-branches.py origin
```

```console
$ go test -shuffle=on -count=1 ./...
ok  	github.com/Sifr-Dev/lockstep	0.025s
ok  	github.com/Sifr-Dev/lockstep/api/tasks	0.005s
ok  	github.com/Sifr-Dev/lockstep/internal/cli	0.004s
ok  	github.com/Sifr-Dev/lockstep/internal/task	0.002s
```

32 اختبار Go بترتيب عشوائي ومع كاشف السباقات، منها إنشاء متزامن وحالة مشتركة بين
الطرفية والواجهة. ويفحص `documentation_test.go` أن هذا الملف يظل يذكر العقد أعلاه،
فلا ينفصل التوثيق عن الواجهة بصمت. السجل في
[docs/verification.md](docs/verification.md).

## الترخيص

MIT، انظر [LICENSE](LICENSE).

---

<p align="center">
  <img src="assets/negative-mark.svg" alt="علامة Negative" width="40" height="40"><br>
  <a href="README.md">English</a>
</p>

</div>

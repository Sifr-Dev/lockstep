<div align="center">

<img src="assets/banner.svg" alt="lockstep — مدير مهام وواجهة HTTP" width="100%">

# lockstep

**مدير مهام آمن التزامن في الذاكرة، بواجهة طرفية تفاعلية وواجهة HTTP بصيغة JSON.**

</div>

<p align="center">
  <strong>العربية</strong> · <a href="README.md">English</a>
</p>

<div dir="rtl" align="right">

> يحفظ `lockstep` المهام في مدير واحد محميّ بـ `RWMutex`،
> ويكشف المدير نفسه عبر طرفية تفاعلية وعقد HTTP واحد.

## نظرة عامة

خدمة مهام صغيرة عن قصد: لكل مهمة معرّف عدد صحيح موجب، وعنوان محدود الطول،
وحالة `pending` أو `done`. تعمل الواجهة الطرفية وواجهة HTTP على الكائن نفسه
`internal/task.Manager`؛ إذا عملتا في عملية واحدة اشتركتا الحالة، وإلا فلا.
لا شيء يُحفظ على القرص.

اسم الوحدة والملف التنفيذي كلاهما `lockstep`.

## المتطلبات

- Go 1.26.3 (نسخة `go.mod` وCI). تم التحقق محليًا على `go1.27.4`.

## البناء والتشغيل

```sh
git clone https://github.com/Sifr-Dev/lockstep.git
cd lockstep
go build -o lockstep .
```

ثم:

```sh
./lockstep                                  # الطرفية فقط
./lockstep --http --addr 127.0.0.1:8080     # الطرفية + HTTP بحالة مشتركة
./lockstep serve --addr 127.0.0.1:8080      # HTTP فقط
```

ويمكن تشغيلها مباشرة عبر `go run .` بنفس الوسائط.

## البدء السريع

```console
$ printf 'add Write the test\nlist\ndone 1\nlist\nquit\n' | go run .
added task 1
1	pending	Write the test
task 1 marked done
1	done	Write the test
```

```sh
curl -i http://127.0.0.1:8080/api/tasks \
  -H 'Content-Type: application/json' \
  -d '{"title":"Write the integration test"}'
```

## الاستخدام

### أوامر الطرفية

| الأمر | المعنى |
|---|---|
| `add <title>` | إنشاء مهمة بحالة `pending` |
| `list` | عرض المهام وحالاتها |
| `done <id>` | تعليم مهمة كمنجزة (متكرّر بلا أثر إضافي) |
| `delete <id>` | حذف مهمة |
| `help` | عرض المساعدة |
| `quit` | الخروج |

الإدخال غير الصالح يُبلَّغ كخطأ دون إنهاء الجلسة، و`Ctrl-D` أو `quit` ينهيانها.

### واجهة HTTP

| الطريقة | المسار | النجاح |
|---|---|---|
| `GET` | `/api/tasks` | `200` مع `{"tasks":[...]}` |
| `POST` | `/api/tasks` | `201` مع ترويسة `Location` |
| `GET` | `/api/tasks/{id}` | `200` مع `{"task":{...}}` |
| `PATCH` | `/api/tasks/{id}` | `200`، يقلب الحالة بين `pending` و`done` |
| `DELETE` | `/api/tasks/{id}` | `204` |

شكل المهمة:

```json
{"id":1,"title":"Write the integration test","status":"pending"}
```

شكل الخطأ ثابت دائمًا:

```json
{"error":{"code":"task_not_found","message":"task not found"}}
```

| الرمز | الحالة |
|---|---|
| `invalid_json` | جسم ليس كائن JSON صالحًا أو فيه حقول غير معروفة |
| `invalid_title` | عنوان فارغ أو أطول من `200` محرف |
| `invalid_id` | معرّف غير عدد صحيح موجب |
| `task_not_found` | لا مهمة بهذا المعرّف |
| `route_not_found` | مسار غير معروف |
| `method_not_allowed` | طريقة غير مدعومة للمسار |
| `request_too_large` | جسم أكبر من `64 KiB` |
| `unsupported_media_type` | `Content-Type` ليس `application/json` |
| `internal_error` | خطأ داخلي غير متوقّع أثناء الإنشاء |

ملاحظة: صيغة الاستعلام القديمة `PATCH /api/tasks?id=N` ليست جزءًا من هذا
العقد؛ المسار المعتمد هو `/api/tasks/{id}`.

## البنية

```text
main.go                    واجهة الطرفية وتشغيل HTTP الاختياري
internal/cli/              تحليل الأوامر وإخراج الطرفية
internal/task/             المدير المحمي بـ RWMutex ونموذج المجال
api/tasks/index.go         معالج HTTP القابل للحقن وعقد JSON
.github/scripts/           فحص فرع تشغيل CI
documentation_test.go      تأكيدات تطابق README مع العقد
```

اختبار `documentation_test.go` يفشل إذا توقّف README عن ذكر عناصر العقد
الأساسية، فلا تنحرف الوثائق عن الواجهة بصمت.

## الإعدادات والحدود

| العَلَم أو الحد | القيمة | المعنى |
|---|---|---|
| `--addr` | `127.0.0.1:8080` | عنوان استماع HTTP |
| `--http` | معطّل | تشغيل HTTP بجانب الطرفية بحالة مشتركة |
| العنوان | `200` محرف Unicode مطبوع | بعد التشذيب |
| جسم الطلب | `64 KiB` | للطلبات المنشئة |
| `Content-Type` | `application/json` | إلزامي للإنشاء |

لا متغيرات بيئة ولا ملف إعدادات.

## التحقق

```sh
gofmt -l .
go vet ./...
go test -shuffle=on -count=1 ./...
go test -race -count=1 ./...
go build ./...
python3 .github/scripts/check-push-branches.py origin
```

نتيجة التشغيل على هذا الجهاز (2026-11-29، Go 1.27.4):

```text
ok  github.com/Sifr-Dev/lockstep                1.037s
ok  github.com/Sifr-Dev/lockstep/api/tasks      1.021s
ok  github.com/Sifr-Dev/lockstep/internal/cli   1.014s
ok  github.com/Sifr-Dev/lockstep/internal/task  1.013s
```

فحص HTTP حي: `POST` أعاد `201` مع `Location: /api/tasks/1`، و`PATCH` أعاد
`200`، و`DELETE` أعاد `204`، ثم `GET` للمعرّف المحذوف أعاد `404`.

## استكشاف الأخطاء وإصلاحها

| العَرَض | السبب | المعالجة |
|---|---|---|
| `415` مع `unsupported_media_type` | لا ترويسة `Content-Type: application/json` | أضف الترويسة صراحةً |
| `400` مع `invalid_json` | جسم غير صالح أو حقل زائد | أرسل `{"title":"..."}` فقط |
| `400` مع `invalid_title` | عنوان فارغ أو أكبر من `200` محرف | اختصر العنوان |
| الحالة تختفي بعد إعادة التشغيل | لا استمرارية | استخدم عملية واحدة مستمرة، أو صدّر النتائج بنفسك |
| الطرفية وHTTP لا تشتركان في المهام | عملية مستقلة لكل واحد | شغّل `./lockstep --http` لتشغيلهما على مدير واحد |
| `PATCH` يقلب الحالة بدل ضبطها | العقد يقلب لا يضبط | استدعِه مرة واحدة فقط لتحصل على `done` |
| `405` على `PUT` | غير مدعوم | استخدم `PATCH` |

## قيود معروفة

- كل شيء يُفقد عند إعادة التشغيل؛ لا استمرارية ولا تصدير.
- لا مستخدمين ولا جلسات ولا صلاحيات ولا سجل تدقيق.
- المعرّفات تزايدية داخل العملية ولا تثبت عبر إعادات التشغيل.
- لا ترقيم صفحات ولا تصفية على `GET /api/tasks`.
- لا TLS؛ العنوان الافتراضي loopback، ولا تُعرَّض الخدمة بلا وكيل عكسي.
- التسمية توحي بالتنسيق بين العمليات، لكن الشيفرة لا تفعل ذلك.

## التوثيق الإنجليزي

- [README.md](README.md) — النظرة العامة والعقد الكامل وحدود الأمان.
- [LICENSE](LICENSE) — رخصة MIT.

## الترخيص

MIT. راجع [LICENSE](LICENSE).

---

<p align="center">
  <img src="assets/negative-mark.svg" alt="علامة Negative" width="40" height="40"><br>
  جزء من محفظة <strong>Negative</strong> · <a href="README.md">English</a>
</p>

</div>

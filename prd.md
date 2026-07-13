می‌خواهم یک ابزار حرفه‌ای و ماژولار DevOps/Network Toolbox با زبان Go بسازی که کاملاً در محیط ترمینال اجرا شود و رابط کاربری TUI تمیز، سریع و حرفه‌ای داشته باشد.

نام موقت پروژه:

`opsdoctor`

هدف پروژه این است که مجموعه‌ای از ابزارهای عیب‌یابی شبکه، DNS، SSL، HTTP، Routing و Connectivity را در یک اپلیکیشن واحد فراهم کند؛ به‌گونه‌ای که کاربر بتواند چندین تست را هم‌زمان اجرا کند، نتایج را در پنجره‌های جدا ببیند و از طریق Shortcut و Modal ورودی‌های جدید ثبت کند.

## تکنولوژی‌های پیشنهادی

از این کتابخانه‌ها استفاده کن:

* Go 1.24 یا جدیدتر
* Bubble Tea برای مدیریت TUI
* Lip Gloss برای طراحی UI
* Bubbles برای Table، Text Input، Spinner، Viewport و Progress
* Cobra برای CLI commands
* Viper برای Configuration
* `context.Context` برای cancellation و timeout
* goroutine و channel برای اجرای concurrent taskها
* structured logging با `slog`
* تست‌ها با پکیج استاندارد `testing`

معماری باید Clean، ماژولار و قابل توسعه باشد.

## ساختار کلی رابط کاربری

رابط اصلی باید شبیه یک DevOps Workbench باشد.

صفحه اصلی شامل این قسمت‌ها باشد:

1. Sidebar سمت چپ برای لیست ابزارها
2. Main Workspace برای نمایش نتیجه ابزار فعال
3. Task Bar برای نمایش تست‌های در حال اجرا
4. Status Bar پایین صفحه
5. Modal برای گرفتن ورودی از کاربر
6. Help Modal برای نمایش Shortcutها
7. Notification/Toast برای خطا، موفقیت و Warning

ابزارها در Sidebar:

* Dashboard
* SSL Checker
* DNS Checker
* HTTP Inspector
* Ping Doctor
* Traceroute
* MTR-like Trace
* BGP / ASN Trace
* TCP Port Checker
* WHOIS Lookup
* IP Information
* Reverse DNS
* MTU Checker
* Network Interface Inspector
* Task Manager
* History
* Settings

## Shortcutها

حداقل Shortcutهای زیر پیاده‌سازی شوند:

* `q`: خروج
* `?`: نمایش Help
* `Ctrl+C`: لغو Task فعال
* `Ctrl+N`: ساخت Task جدید
* `Tab`: جابه‌جایی بین Panelها
* `Shift+Tab`: جابه‌جایی معکوس
* `Enter`: باز کردن ابزار یا جزئیات
* `Esc`: بستن Modal
* `/`: Search
* `r`: اجرای مجدد تست
* `d`: نمایش Details
* `s`: نمایش Summary
* `l`: نمایش Raw Logs
* `x`: حذف Task
* `Space`: Pause/Resume در ابزارهایی که پشتیبانی می‌کنند
* کلیدهای عددی برای جابه‌جایی سریع بین Workspaceها

Shortcutها نباید در Text Input تداخل ایجاد کنند.

## سیستم Task و Multitasking

کاربر باید بتواند چندین تست را هم‌زمان اجرا کند.

برای مثال:

* هم‌زمان ۱۰ مقصد را Ping کند
* دو دامنه را SSL Check کند
* یک Traceroute اجرا کند
* چند DNS Query جداگانه داشته باشد

هر Task باید دارای این اطلاعات باشد:

* ID
* Type
* Target
* Status
* Start Time
* Elapsed Time
* Progress
* Result Summary
* Error
* Context Cancel Function

Statusهای Task:

* Queued
* Running
* Success
* Warning
* Failed
* Cancelled
* Timeout

Taskها باید مستقل باشند و هنگ کردن یک Task نباید UI را Block کند.

برای جلوگیری از مصرف بیش‌ازحد منابع، یک Worker Pool قابل تنظیم بساز.

## الگوی نمایش نتیجه ابزارها

هر ابزار باید حداقل سه View داشته باشد:

### Summary View

در ابتدا یک خلاصه ساده و قابل فهم نمایش بده.

مثلاً در SSL Checker:

* SSL Status: Healthy
* Certificate Valid: Yes
* Hostname Match: Yes
* Chain Valid: Yes
* Days Remaining: 71
* TLS Version: TLS 1.3
* Response Status: 200
* Response Time: 182ms
* Overall Status: OK

رنگ‌بندی:

* سبز: سالم
* زرد: Warning
* قرمز: Error
* خاکستری: Unknown
* آبی: Information

### Details View

تمام جزئیات فنی و قابل تحلیل را نمایش بده.

### Raw View

داده خام، Packet-like output، Headerها، DNS response یا نتیجه دستورات را نمایش بده.

## SSL Checker

SSL Checker باید قابلیت‌های زیر را داشته باشد:

* دریافت Domain یا `host:port`
* پورت پیش‌فرض 443
* TLS handshake
* نمایش TLS version
* نمایش Cipher Suite
* نمایش ALPN
* نمایش SNI
* بررسی hostname verification
* بررسی certificate chain
* بررسی Root CA
* بررسی Intermediate CAها
* نمایش Issuer
* نمایش Subject
* نمایش SANها
* نمایش Serial Number
* نمایش Signature Algorithm
* نمایش Public Key Algorithm
* نمایش تاریخ صدور و انقضا
* نمایش تعداد روز باقی‌مانده
* Warning برای گواهی نزدیک انقضا
* بررسی Expired بودن
* بررسی Self-Signed بودن
* بررسی Weak TLS Version
* بررسی Weak Cipher
* بررسی OCSP stapling در صورت امکان
* بررسی HTTP Redirect از HTTP به HTTPS
* دریافت HTTP Response روی HTTPS
* نمایش Status Code
* نمایش Response Time
* نمایش Response Headers
* نمایش Server Header
* نمایش HSTS
* نمایش Security Headerهای مهم
* نمایش Certificate PEM در Raw View
* امکان Export نتیجه به JSON

Summary باید یک امتیاز Health Score از ۰ تا ۱۰۰ بدهد.

## DNS Checker

DNS Checker باید یک دامنه، Record Type و DNS Serverها را دریافت کند.

Record Typeها:

* A
* AAAA
* CNAME
* MX
* TXT
* NS
* SOA
* CAA
* PTR
* SRV
* ANY در صورت پشتیبانی

به‌صورت پیش‌فرض Query از چند Resolver عمومی و ایرانی انجام شود.

Resolverهای جهانی:

* Cloudflare `1.1.1.1`
* Google `8.8.8.8`
* Quad9 `9.9.9.9`
* OpenDNS `208.67.222.222`
* AdGuard `94.140.14.14`

Resolverهای ایران باید از طریق Configuration قابل تعریف باشند و Hard-code غیرقابل تغییر نباشند.

برای هر Resolver نمایش بده:

* Resolver Name
* Resolver IP
* Query Time
* Response Code
* Answer Records
* TTL
* Authoritative Flag
* Truncated Flag
* DNSSEC Status
* Timeout
* Error

نتایج Resolverها با هم مقایسه شوند.

موارد مهم:

* اختلاف IP بین Resolverها
* Split-Horizon DNS
* تفاوت DNS داخل شبکه و خارج شبکه
* NXDOMAIN inconsistency
* TTL inconsistency
* DNS poisoning suspicion
* Missing records
* CNAME chain
* DNSSEC validation
* Response latency

کاربر باید بتواند Resolver داخلی سازمان را نیز اضافه کند.

در Summary بنویس:

* Public DNS Status
* Internal DNS Status
* Records Consistent
* Fastest Resolver
* Slowest Resolver
* DNSSEC
* Split DNS Detected
* Overall Health

## Ping Doctor

Ping Doctor صرفاً یک Ping ساده نباشد و مانند ابزار تشخیصی حرفه‌ای رفتار کند.

قابلیت‌ها:

* اجرای Ping هم‌زمان روی چندین مقصد
* IPv4 و IPv6
* انتخاب Count
* Interval
* Timeout
* Packet Size
* Continuous Mode
* امکان Pause و Resume
* امکان اضافه یا حذف مقصد در زمان اجرا
* نمایش Live Result

برای هر Target نمایش بده:

* Hostname
* Resolved IP
* Sent
* Received
* Lost
* Packet Loss Percentage
* Minimum RTT
* Maximum RTT
* Average RTT
* Median RTT
* Standard Deviation
* Jitter
* Last RTT
* DNS Resolve Time
* Current Status
* Consecutive Failures
* Uptime Percentage

Ping Doctor باید مشکلات احتمالی را تشخیص دهد:

* Host unreachable
* DNS resolution problem
* High latency
* Packet loss
* High jitter
* Intermittent connectivity
* Routing instability
* ICMP blocked احتمالاً
* IPv4 works but IPv6 fails
* IPv6 works but IPv4 fails

Summary باید جمله‌های قابل فهم تولید کند، مانند:

* اتصال پایدار است.
* Packet loss برابر ۸٪ است و از حد مجاز بیشتر است.
* Latency نوسان زیادی دارد.
* DNS resolve موفق است ولی ICMP پاسخ نمی‌دهد.
* مقصد از طریق IPv4 در دسترس است اما IPv6 مشکل دارد.

یک جدول Live برای چند Target بساز.

امکان Sparkline متنی برای RTT اخیر هر Target اضافه کن.

## Traceroute

Traceroute باید این موارد را پشتیبانی کند:

* ICMP
* UDP
* TCP traceroute
* IPv4
* IPv6
* انتخاب Max Hops
* Timeout
* تعداد Probe در هر Hop
* Reverse DNS اختیاری

برای هر Hop نمایش بده:

* Hop Number
* IP
* Hostname
* RTT Probe 1
* RTT Probe 2
* RTT Probe 3
* Average RTT
* Packet Loss
* ASN
* Organization
* Country
* Private/Public IP
* Timeout

مشکلات احتمالی را مشخص کن:

* Routing loop
* Sudden latency increase
* Packet loss starting at a hop
* Private network hop
* MPLS-like path در صورت تشخیص
* Destination not reached
* Asymmetric route cannot be confirmed ولی به‌عنوان محدودیت ذکر شود

## MTR-like Tool

یک ابزار مشابه MTR بساز که Traceroute و Ping را ترکیب کند.

برای هر Hop به‌صورت Live:

* Loss%
* Sent
* Last
* Avg
* Best
* Worst
* StDev
* Jitter

اجرای آن باید قابل Stop، Pause و Resume باشد.

## BGP و ASN Trace

برای هر IP موجود در مسیر Traceroute:

* ASN
* AS Name
* Prefix
* RIR
* Country
* Registry
* BGP Prefix
* Organization

را نمایش بده.

یک AS Path خلاصه تولید کن:

`AS12345 -> AS6453 -> AS15169`

برای IPهای Private مقدار مناسب نمایش داده شود.

طراحی Providerها به‌صورت Interface باشد تا بعداً بتوان Providerهای زیر را اضافه کرد:

* Team Cymru
* RIPEstat
* RouteViews
* Local ASN Database
* MaxMind
* IPInfo

در نسخه اول حداقل یک Provider واقعی و یک Mock Provider پیاده‌سازی کن.

Cache با TTL برای ASN lookup بساز.

## HTTP Inspector

قابلیت‌ها:

* GET
* HEAD
* POST ساده
* Custom Headers
* Custom User-Agent
* Timeout
* Follow Redirect
* Disable Redirect
* Proxy اختیاری
* IPv4/IPv6 preference

نمایش بده:

* DNS Lookup Time
* TCP Connect Time
* TLS Handshake Time
* Time to First Byte
* Total Time
* Status Code
* HTTP Version
* Redirect Chain
* Request Headers
* Response Headers
* Response Size
* Content Type
* Remote IP
* TLS Details
* Compression
* Cookies
* Security Headers

در Details، Timeline درخواست را نمایش بده.

## TCP Port Checker

قابلیت بررسی چند Host و چند Port به‌صورت هم‌زمان:

* TCP connect
* Timeout
* Banner grabbing اختیاری
* TLS detection
* Latency
* Open/Closed/Filtered-like status

Presetها:

* Web
* Database
* Mail
* Kubernetes
* Monitoring
* Custom

## WHOIS و IP Information

WHOIS:

* Domain registrar
* Creation date
* Expiration date
* Name servers
* Status
* Registrant fields در صورت عمومی بودن

IP Information:

* ASN
* Organization
* Country
* Region
* City در صورت وجود
* Prefix
* Reverse DNS
* Private/Public
* IPv4/IPv6
* RIR

Providerها به‌صورت Adapter و قابل تعویض باشند.

## Network Interface Inspector

اطلاعات سیستم محلی:

* Interfaceها
* IP Addressها
* MAC Address
* MTU
* Interface State
* Default Gateway
* Routing Table
* DNS Servers
* Public IP
* Active Connections
* Listening Ports

اجرای دستورهای سیستمی باید OS-aware باشد.

حداقل Linux را کامل پشتیبانی کن.

برای macOS و Windows abstraction ایجاد کن، حتی اگر همه قابلیت‌ها در نسخه اول کامل نباشند.

## History

تمام تست‌های اجراشده در History ذخیره شوند.

از SQLite استفاده کن.

ذخیره شود:

* Task ID
* Tool Type
* Target
* Input Parameters
* Start Time
* End Time
* Status
* Summary
* Result JSON

قابلیت‌ها:

* Search
* Filter
* Re-run
* Delete
* Export JSON
* Export Text

ذخیره‌سازی History باید قابل خاموش شدن باشد.

## Configuration

فایل Config در مسیر مناسب سیستم‌عامل ذخیره شود.

مثلاً در Linux:

`~/.config/opsdoctor/config.yaml`

موارد قابل تنظیم:

* Theme
* Timeouts
* Worker Count
* DNS Resolvers
* Internal DNS Servers
* SSL Expiry Warning Days
* Ping Interval
* Ping Packet Count
* Traceroute Mode
* ASN Provider
* HTTP User-Agent
* History Enabled
* History Retention Days
* Proxy
* Default Export Directory

Environment Variableها نیز پشتیبانی شوند.

Prefix:

`OPSDOCTOR_`

## معماری پروژه

ساختار پیشنهادی:

```text
cmd/
  root.go
  tui.go
  check.go

internal/
  app/
  tui/
    model.go
    update.go
    view.go
    keys.go
    theme.go
    modal.go
    components/
  task/
    manager.go
    worker.go
    events.go
  tools/
    sslcheck/
    dnscheck/
    pingdoctor/
    traceroute/
    mtr/
    bgp/
    httpinspect/
    tcpcheck/
    whois/
    ipinfo/
    interfaces/
  network/
  providers/
    asn/
    geoip/
    whois/
  history/
  config/
  export/
  platform/
  diagnostics/
  domain/

pkg/
  models/
  result/
  health/
```

هر ابزار باید Interface مشترکی داشته باشد، شبیه:

```go
type Tool interface {
    Name() string
    Validate(input Input) error
    Run(ctx context.Context, input Input, events chan<- Event) (Result, error)
}
```

هر ابزار بتواند Progress Event و Partial Result ارسال کند.

## Health Engine

یک موتور مرکزی برای تحلیل نتایج بساز.

این موتور باید:

* Errorها را دسته‌بندی کند
* Warningها را استخراج کند
* Health Score تولید کند
* Summary انسانی تولید کند
* Recommended Action ارائه دهد

ساختار نمونه:

```go
type DiagnosticFinding struct {
    Severity    Severity
    Code        string
    Title       string
    Description string
    Evidence    []string
    Suggestion  string
}
```

Severity:

* Info
* Healthy
* Warning
* Critical
* Unknown

نتیجه هر Tool باید شامل این موارد باشد:

```go
type Result struct {
    Summary   Summary
    Findings  []DiagnosticFinding
    Details   any
    Raw       any
    Metrics   map[string]float64
    StartedAt time.Time
    EndedAt   time.Time
}
```

## مدیریت خطا

خطاها نباید باعث Crash شدن TUI شوند.

موارد زیر مدیریت شوند:

* Timeout
* Context cancellation
* DNS failure
* Permission denied
* Raw socket permission
* Unsupported platform
* Provider unavailable
* API rate limit
* Invalid input
* Network unreachable
* Partial result

در صورت نیاز به Permission خاص، پیام دقیق و راه‌حل نمایش داده شود.

مثلاً برای ICMP raw socket:

* استفاده از unprivileged ping socket در Linux در صورت امکان
* fallback مناسب
* نمایش راهنمای تنظیم permission

## تست

برای بخش‌های زیر Unit Test بنویس:

* DNS result comparison
* SSL expiration calculation
* Health score
* Ping statistics
* Jitter calculation
* Traceroute hop analysis
* ASN path generation
* Config loading
* Input validation
* Task cancellation
* History repository

برای شبکه از Mock و Fake Provider استفاده کن تا تست‌ها وابسته به اینترنت نباشند.

## خروجی CLI غیرتعاملی

علاوه بر TUI، ابزار باید Non-interactive CLI نیز داشته باشد.

مثال:

```bash
opsdoctor ssl example.com
opsdoctor dns example.com --type A
opsdoctor ping 1.1.1.1 8.8.8.8
opsdoctor trace example.com
opsdoctor http https://example.com
opsdoctor tcp example.com --ports 80,443
```

فرمت خروجی:

* table
* json
* yaml
* plain

مثال:

```bash
opsdoctor ssl example.com --output json
```

TUI با دستور زیر اجرا شود:

```bash
opsdoctor
```

یا:

```bash
opsdoctor tui
```

## طراحی UI

UI باید حرفه‌ای، مینیمال و خوانا باشد.

ویژگی‌ها:

* Dark Theme پیش‌فرض
* Light Theme اختیاری
* Responsive terminal sizing
* عدم خراب شدن Layout در Terminal کوچک
* Scroll برای Details
* Table sorting
* Search
* Modalهای واضح
* Borderهای ساده
* عدم استفاده بیش‌ازحد از Emoji
* پشتیبانی مناسب از Terminal بدون True Color
* Spinner برای Taskهای در حال اجرا
* Progress indicator
* Status Badge
* Tooltip یا Help line برای کلیدها

در Header نمایش بده:

* App Name
* Current Tool
* Running Tasks
* Success Count
* Warning Count
* Failed Count

## Modal ساخت Task

با `Ctrl+N` یک Modal باز شود.

ابتدا نوع ابزار انتخاب شود.

سپس بر اساس ابزار Form مناسب نمایش داده شود.

مثلاً SSL Checker:

* Domain
* Port
* Timeout
* Follow Redirect
* Verify Hostname

DNS Checker:

* Domain
* Record Type
* Resolver Group
* Include Internal DNS
* Timeout

Ping Doctor:

* Targets
* Interval
* Count
* Packet Size
* IPv4/IPv6
* Continuous Mode

Validation به‌صورت Live انجام شود.

## مراحل پیاده‌سازی

پروژه را مرحله‌ای بساز.

### فاز اول

* ساختار پروژه
* TUI Shell
* Sidebar
* Workspace
* Modal
* Shortcutها
* Task Manager
* Config
* مدل‌های مشترک
* Mock Task

### فاز دوم

* SSL Checker کامل
* DNS Checker کامل
* Ping Doctor
* History با SQLite
* JSON Export

### فاز سوم

* Traceroute
* MTR
* ASN/BGP Trace
* HTTP Inspector
* TCP Checker

### فاز چهارم

* WHOIS
* IP Information
* Interface Inspector
* Settings UI
* Plugin-like provider architecture
* بهینه‌سازی UI

در هر فاز پروژه باید قابل Build و قابل اجرا باشد.

## خروجی مورد انتظار از تو

ابتدا قبل از نوشتن کد:

1. معماری نهایی را توضیح بده.
2. تصمیم‌های فنی مهم را مشخص کن.
3. ساختار Directory را ارائه بده.
4. مدل‌های اصلی را طراحی کن.
5. Event flow بین TUI و Task Manager را توضیح بده.
6. محدودیت‌های فنی Ping، Traceroute، ASN lookup و DNSSEC را شفاف بنویس.

سپس فاز اول را به‌صورت کامل پیاده‌سازی کن.

کد باید:

* Compile شود
* Idiomatic Go باشد
* Race-safe باشد
* بدون global state غیرضروری باشد
* context-aware باشد
* Testable باشد
* Error wrapping داشته باشد
* Documentation مناسب داشته باشد
* از Dependency Injection ساده استفاده کند
* از Interface فقط در جاهایی استفاده کند که واقعاً نیاز است

بعد از فاز اول، یک README کامل با این موارد بساز:

* معرفی پروژه
* Screenshot placeholder
* Installation
* Build
* Run
* Shortcutها
* Architecture
* Configuration
* Development
* Roadmap

یک Makefile نیز بساز:

```bash
make build
make run
make test
make lint
make fmt
make clean
```

یک `.golangci.yml` مناسب اضافه کن.

همچنین GitHub Actions برای موارد زیر بساز:

* build
* test
* lint
* race test
* build روی Linux، macOS و Windows

از نوشتن کد نمایشی و ناقص خودداری کن. هر بخشی که پیاده‌سازی می‌شود باید production-oriented، قابل تست و قابل توسعه باشد.

const strings = {
  menuLabel: ['Main menu', 'القائمة الرئيسية'],
  browse: ['Select', 'تنقّل'],
  confirm: ['Confirm', 'تأكيد'],
  settings: ['Settings', 'الإعدادات'],
  language: ['Language', 'اللغة'],
  themes: ['Theme', 'الثيم'],
  minimize: ['Minimize to tray', 'تصغير إلى جوار الساعة'],
  trayHint: [
    'Minimize to keep runs in the system tray. Click its icon to return.',
    'صغّر runs ليبقى شغّالًا بجوار الساعة. اضغط على أيقونته للرجوع.',
  ],
  logon: ['Logon', 'تسجيل الدخول'],
  tasks: ['Scheduled tasks', 'المهام المجدولة'],
  services: ['Services', 'الخدمات'],
  drivers: ['Drivers', 'التعريفات'],
  running: ['Running apps', 'التطبيقات النشطة'],
  refresh: ['Refresh', 'تحديث'],
  exit: ['Exit runs', 'إغلاق runs'],
  search: ['Search…', 'بحث…'],
  clear: ['Clear search', 'مسح البحث'],
  enabled: ['Enabled', 'مفعّل'],
  disabled: ['Disabled', 'معطّل'],
  protected: ['Protected', 'محمي'],
  readonly: ['View only', 'للعرض فقط'],
  manual: ['Manual', 'يدوي'],
  boot: ['Boot', 'إقلاع'],
  system: ['System', 'نظام'],
  pending: ['Run once', 'تشغيل لمرة واحدة'],
  unknown: ['Unknown', 'غير معروف'],
  runningState: ['Running', 'قيد التشغيل'],
  enable: ['Enable at logon', 'تفعيل عند تسجيل الدخول'],
  disable: ['Disable at logon', 'تعطيل عند تسجيل الدخول'],
  close: ['Close window', 'إغلاق النافذة'],
  closeHint: [
    'Ask this window to close. Save your work first.',
    'طلب إغلاق النافذة. احفظ عملك أولاً.',
  ],
  scanning: ['Loading…', 'جارٍ التحميل…'],
  empty: ['No entries found', 'لا توجد عناصر'],
  nothing: ['No matches', 'لا توجد نتائج مطابقة'],
  offline: ['Could not connect to Windows. Try refreshing.', 'تعذّر الاتصال بويندوز. جرّب التحديث.'],
  storage: [
    'Changes are locked because local settings could not be read.',
    'تعذّرت قراءة الإعدادات المحلية، لذلك تم قفل التعديل.',
  ],
  partial: ['Windows did not return all entries.', 'تعذّرت قراءة بعض العناصر من ويندوز.'],
  requested: [
    'Close requested. The app may stay in the system tray.',
    'أُرسل طلب الإغلاق. قد يبقى التطبيق في علبة النظام.',
  ],
  locked: ['This item is locked.', 'هذا العنصر مقفل.'],
  blocked: ['Windows did not allow this change.', 'لم يسمح ويندوز بهذا التغيير.'],
  stale: [
    'This entry changed. Check its current state and try again.',
    'تغيّر هذا العنصر. راجع حالته الحالية وحاول مجددًا.',
  ],
  saveError: ['Could not save local settings.', 'تعذّر حفظ الإعدادات محليًا.'],
  check: [
    'Could not confirm the change. Check the current status in Windows.',
    'تعذّر تأكيد التغيير. راجع الحالة الحالية في ويندوز.',
  ],
  dismiss: ['Close', 'إغلاق'],
  about: ['About runs', 'عن runs'],
  whatsNew: ['What’s new', 'وش الجديد؟'],
  selectVersion: ['Select version', 'اختر الإصدار'],
  gotIt: ['Got it', 'تم'],
  checkRelease: ['Check for updates', 'البحث عن تحديثات'],
  checkingRelease: ['Checking GitHub for updates…', 'جارٍ البحث عن تحديثات في GitHub…'],
  currentRelease: ['You’re up to date.', 'عندك أحدث إصدار.'],
  installedRelease: [
    'Version {version} is ready. Reopen runs to use it.',
    'الإصدار {version} جاهز. افتح runs مرة ثانية لتشغيله.',
  ],
  invalidRelease: [
    'Update verification failed. Nothing was installed.',
    'تعذّر التحقق من التحديث. لم يتم تثبيته.',
  ],
  unavailableRelease: [
    'Couldn’t check GitHub. Try again later.',
    'تعذّر الاتصال بـ GitHub. جرّب لاحقًا.',
  ],
  writeRelease: [
    'Couldn’t install the update. Try moving runs to a writable folder.',
    'تعذّر تثبيت التحديث. جرّب نقل runs إلى مجلد تقدر تكتب فيه.',
  ],
  autoRelease: [
    'Signed updates install automatically when you open runs.',
    'يتثبّت التحديث الموقّع تلقائيًا عند فتح runs.',
  ],
  explain: [
    'Logon switches affect the next sign-in. Use Running apps to request a window close. Red locks protect sensitive items.',
    'تؤثر مفاتيح التشغيل على تسجيل الدخول القادم. يمكنك طلب إغلاق نافذة من قسم التطبيقات النشطة. القفل الأحمر يحمي العناصر الحساسة.',
  ],
  reference: ['Microsoft references', 'مراجع مايكروسوفت'],
  licenses: ['Third-party notices', 'تراخيص المكوّنات'],
}
const reasons = {
  storage: strings.storage,
  core: [
    'This component supports Windows sign-in, system sessions or core processes. Disabling it could make Windows unstable.',
    'يدعم هذا المكوّن تسجيل الدخول أو جلسات النظام أو عمليات ويندوز الأساسية. تعطيله قد يسبب عدم استقرار النظام.',
  ],
  rpc: [
    'Windows and many apps depend on RPC and COM to communicate. Stopping this service can break other services.',
    'يعتمد ويندوز وبرامج كثيرة على خدمات الاتصال بين العمليات. إيقافها قد يعطّل خدمات أخرى.',
  ],
  devices: [
    'Device detection and power management depend on this component.',
    'يعتمد اكتشاف الأجهزة وإدارة الطاقة على هذا المكوّن.',
  ],
  schedule: [
    'Windows relies on Task Scheduler for automatic maintenance and system jobs.',
    'يعتمد ويندوز على جدولة المهام للصيانة التلقائية ومهام النظام.',
  ],
  events: [
    'Windows uses event logs for security auditing and diagnosing system errors.',
    'يستخدم ويندوز سجلات الأحداث لمراقبة الأمان وتشخيص أخطاء النظام.',
  ],
  network: [
    'Changing this service could disrupt network access or name resolution.',
    'قد يؤدي تغيير هذه الخدمة إلى تعطيل الاتصال بالشبكة أو ترجمة أسماء النطاقات.',
  ],
  security: [
    'This may be part of device security or access controls. Turning it off could weaken protection.',
    'قد يكون هذا العنصر جزءًا من أمان الجهاز أو ضوابط الوصول. تعطيله قد يضعف الحماية.',
  ],
  updates: [
    'Disabling this component may interrupt Windows installation, repair or security updates.',
    'قد يؤدي تعطيله إلى مقاطعة تثبيت ويندوز أو إصلاحه أو تحديثات الأمان.',
  ],
  driver: [
    'Windows may need this driver for startup, storage or connected hardware. Drivers are always locked.',
    'قد يحتاج ويندوز هذا التعريف للإقلاع أو التخزين أو تشغيل الأجهزة المتصلة. جميع التعريفات مقفلة.',
  ],
  windowsTask: [
    'This Microsoft task may support updates, maintenance or Windows security.',
    'قد تدعم هذه المهمة من مايكروسوفت التحديثات أو الصيانة أو أمان ويندوز.',
  ],
  windows: [
    'This file is in a Windows system location. runs locks these entries to prevent accidental changes.',
    'هذا الملف في مجلد تابع لويندوز. يقفل التطبيق هذه العناصر لمنع التعديلات غير المقصودة.',
  ],
  once: [
    'This one-time command may finish an installation or update at the next sign-in.',
    'قد يُكمل هذا الأمر المؤقت تثبيتًا أو تحديثًا عند تسجيل الدخول التالي.',
  ],
  services: [
    'Services can depend on each other. runs shows their startup type and keeps them read-only.',
    'قد تعتمد الخدمات على بعضها. يعرض التطبيق نوع بدء تشغيلها ويمنع تعديلها.',
  ],
  tasks: [
    'Scheduled tasks may handle maintenance or updates. runs does not change their triggers or status.',
    'قد تنفّذ المهام المجدولة الصيانة أو التحديثات. لا يغيّر التطبيق مشغّلاتها أو حالتها.',
  ],
  machine: [
    'This entry is shared, privileged or outside your current account. It is locked for inspection.',
    'هذا العنصر مشترك أو له صلاحيات خاصة أو خارج حسابك الحالي، وهو للعرض فقط.',
  ],
  unsupported: [
    'This app is not on the list of supported personal apps.',
    'هذا التطبيق غير مدعوم حالياً.',
  ],
  unverified: [
    'runs could not match this file to a supported, digitally signed app. Its controls are locked.',
    'تعذّر التأكد من أن الملف لتطبيق مدعوم وموقّع رقميًا، لذلك قُفل التحكم به.',
  ],
  unknown: [
    'This startup format is not recognized. Its settings will stay unchanged.',
    'صيغة التشغيل غير معروفة. ستبقى إعداداته دون تغيير.',
  ],
  noWindow: [
    'No visible window was found. To avoid losing work, runs does not force background processes to stop.',
    'لم يتم العثور على نافذة ظاهرة. لتفادي فقدان عملك، لا يوقف التطبيق عمليات الخلفية بالقوة.',
  ],
}

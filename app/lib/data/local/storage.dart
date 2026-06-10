// Conditional export: uses dart:io on native, dart:html on web.
export 'storage_native.dart'
  if (dart.library.html) 'storage_web.dart';

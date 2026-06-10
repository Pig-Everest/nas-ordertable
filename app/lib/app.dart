import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'core/router.dart';
import 'core/theme.dart';
import 'data/local/storage.dart';

final localStorageProvider = FutureProvider<LocalStorage>((ref) async {
  return LocalStorage.getInstance();
});

class OrderTableApp extends ConsumerWidget {
  const OrderTableApp({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    return MaterialApp.router(
      title: 'Daily OrderTable',
      theme: appTheme,
      darkTheme: darkAppTheme,
      routerConfig: router,
      debugShowCheckedModeBanner: false,
    );
  }
}

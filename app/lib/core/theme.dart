import 'package:flutter/material.dart';

final appTheme = ThemeData(
  useMaterial3: true,
  colorSchemeSeed: const Color(0xFF2196F3),
  brightness: Brightness.light,
  appBarTheme: const AppBarTheme(
    centerTitle: true,
  ),
  cardTheme: CardThemeData(
    elevation: 1,
    shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(12)),
  ),
  floatingActionButtonTheme: const FloatingActionButtonThemeData(
    elevation: 3,
  ),
);

final darkAppTheme = ThemeData(
  useMaterial3: true,
  colorSchemeSeed: const Color(0xFF2196F3),
  brightness: Brightness.dark,
  appBarTheme: const AppBarTheme(
    centerTitle: true,
  ),
  cardTheme: CardThemeData(
    elevation: 1,
    shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(12)),
  ),
);

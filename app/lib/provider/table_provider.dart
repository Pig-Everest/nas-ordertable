import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../data/repository/table_repository.dart';

final tableListProvider = FutureProvider.family<List<Map<String, dynamic>>, String?>((ref, date) async {
  final repo = ref.watch(tableRepositoryProvider);
  return repo.list(date: date);
});

final tableDetailProvider = FutureProvider.family<Map<String, dynamic>, String>((ref, id) async {
  final repo = ref.watch(tableRepositoryProvider);
  return repo.getById(id);
});

final tableNotifierProvider = StateNotifierProvider<TableNotifier, AsyncValue<void>>((ref) {
  final repo = ref.watch(tableRepositoryProvider);
  return TableNotifier(repo, ref);
});

class TableNotifier extends StateNotifier<AsyncValue<void>> {
  final TableRepository _repo;
  final Ref _ref;

  TableNotifier(this._repo, this._ref) : super(const AsyncValue.data(null));

  Future<void> create(Map<String, dynamic> data) async {
    state = const AsyncValue.loading();
    try {
      await _repo.create(data);
      _ref.invalidate(tableListProvider);
      state = const AsyncValue.data(null);
    } catch (e) {
      state = AsyncValue.error(e, StackTrace.current);
    }
  }

  Future<void> update(String id, Map<String, dynamic> data) async {
    try {
      await _repo.update(id, data);
      _ref.invalidate(tableDetailProvider(id));
      _ref.invalidate(tableListProvider);
    } catch (e) {
      state = AsyncValue.error(e, StackTrace.current);
    }
  }

  Future<void> delete(String id) async {
    try {
      await _repo.delete(id);
      _ref.invalidate(tableListProvider);
    } catch (e) {
      state = AsyncValue.error(e, StackTrace.current);
    }
  }

  Future<void> share(String tableId, String username, String permission) async {
    try {
      await _repo.share(tableId, username, permission);
    } catch (e) {
      state = AsyncValue.error(e, StackTrace.current);
    }
  }
}

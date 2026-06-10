import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../data/repository/task_repository.dart';

final taskListProvider = FutureProvider.family<List<Map<String, dynamic>>, String>((ref, tableId) async {
  final repo = ref.watch(taskRepositoryProvider);
  return repo.listByTable(tableId);
});

final taskNotifierProvider = StateNotifierProvider<TaskNotifier, AsyncValue<void>>((ref) {
  final repo = ref.watch(taskRepositoryProvider);
  return TaskNotifier(repo, ref);
});

class TaskNotifier extends StateNotifier<AsyncValue<void>> {
  final TaskRepository _repo;
  final Ref _ref;

  TaskNotifier(this._repo, this._ref) : super(const AsyncValue.data(null));

  Future<void> create(String tableId, Map<String, dynamic> data) async {
    state = const AsyncValue.loading();
    try {
      await _repo.create(tableId, data);
      _ref.invalidate(taskListProvider(tableId));
      state = const AsyncValue.data(null);
    } catch (e) {
      state = AsyncValue.error(e, StackTrace.current);
    }
  }

  Future<void> update(String id, Map<String, dynamic> data) async {
    try {
      await _repo.update(id, data);
    } catch (e) {
      state = AsyncValue.error(e, StackTrace.current);
    }
  }

  Future<void> toggleComplete(String id, bool isCompleted, int version) async {
    try {
      await _repo.update(id, {'is_completed': isCompleted, 'version': version});
    } catch (e) {
      state = AsyncValue.error(e, StackTrace.current);
    }
  }

  Future<void> delete(String id) async {
    try {
      await _repo.delete(id);
    } catch (e) {
      state = AsyncValue.error(e, StackTrace.current);
    }
  }

  Future<void> reorder(String tableId, List<Map<String, dynamic>> tasks) async {
    try {
      await _repo.reorder(tableId, tasks);
    } catch (e) {
      state = AsyncValue.error(e, StackTrace.current);
    }
  }
}

import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../app.dart';

final syncStatusProvider = FutureProvider.family<SyncStatus, void>((ref, _) async {
  final storageAsync = ref.watch(localStorageProvider);
  final storage = storageAsync.requireValue;
  final pendingCount = await storage.getPendingCount();
  final lastSync = await storage.getSyncState('last_sync_at');
  final cursor = await storage.getSyncState('last_sync_cursor');
  return SyncStatus(
    pendingCount: pendingCount,
    lastSyncAt: lastSync != null ? int.parse(lastSync) : null,
    lastCursor: cursor != null ? int.parse(cursor) : null,
  );
});

class SyncStatus {
  final int pendingCount;
  final int? lastSyncAt;
  final int? lastCursor;

  SyncStatus({required this.pendingCount, this.lastSyncAt, this.lastCursor});

  bool get isUpToDate => pendingCount == 0;
  String get lastSyncText {
    if (lastSyncAt == null) return 'Never synced';
    final dt = DateTime.fromMillisecondsSinceEpoch(lastSyncAt!);
    return 'Last sync: ${dt.hour}:${dt.minute.toString().padLeft(2, '0')}';
  }
}

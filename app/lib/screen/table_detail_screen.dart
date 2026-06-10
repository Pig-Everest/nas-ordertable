import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../provider/table_provider.dart';
import '../provider/task_provider.dart';
import '../widget/task_tile.dart';
import '../widget/add_task_dialog.dart';

class TableDetailScreen extends ConsumerStatefulWidget {
  final String tableId;
  const TableDetailScreen({super.key, required this.tableId});

  @override
  ConsumerState<TableDetailScreen> createState() => _TableDetailScreenState();
}

class _TableDetailScreenState extends ConsumerState<TableDetailScreen> {
  @override
  Widget build(BuildContext context) {
    final tableAsync = ref.watch(tableDetailProvider(widget.tableId));
    final tasksAsync = ref.watch(taskListProvider(widget.tableId));

    return Scaffold(
      appBar: AppBar(
        title: tableAsync.when(
          data: (table) => Text(table['title'] as String? ?? 'Tasks'),
          loading: () => const Text('Loading...'),
          error: (_, __) => const Text('Error'),
        ),
        actions: [
          tableAsync.when(
            data: (table) => PopupMenuButton(
              itemBuilder: (ctx) => [
                const PopupMenuItem(value: 'share', child: Text('Share')),
                const PopupMenuItem(value: 'delete', child: Text('Delete', style: TextStyle(color: Colors.red))),
              ],
              onSelected: (action) async {
                if (action == 'delete') {
                  final confirmed = await showDialog<bool>(
                    context: context,
                    builder: (ctx) => AlertDialog(
                      title: const Text('Delete Table'),
                      content: const Text('Are you sure? All tasks will be deleted.'),
                      actions: [
                        TextButton(onPressed: () => Navigator.pop(ctx, false), child: const Text('Cancel')),
                        TextButton(onPressed: () => Navigator.pop(ctx, true), child: const Text('Delete', style: TextStyle(color: Colors.red))),
                      ],
                    ),
                  );
                  if (confirmed == true && context.mounted) {
                    await ref.read(tableNotifierProvider.notifier).delete(widget.tableId);
                    if (context.mounted) Navigator.pop(context);
                  }
                } else if (action == 'share') {
                  _showShareDialog(context);
                }
              },
            ),
            loading: () => const SizedBox.shrink(),
            error: (_, __) => const SizedBox.shrink(),
          ),
        ],
      ),
      body: Column(
        children: [
          tasksAsync.when(
            data: (tasks) {
              final completed = tasks.where((t) => t['is_completed'] == true).length;
              final total = tasks.length;
              if (total == 0) return const SizedBox.shrink();
              return Padding(
                padding: const EdgeInsets.all(16),
                child: Column(children: [
                  Text('$completed / $total completed', style: Theme.of(context).textTheme.bodyMedium?.copyWith(color: Colors.grey)),
                  const SizedBox(height: 8),
                  ClipRRect(borderRadius: BorderRadius.circular(8), child: LinearProgressIndicator(value: completed / total, minHeight: 6)),
                ]),
              );
            },
            loading: () => const SizedBox.shrink(),
            error: (_, __) => const SizedBox.shrink(),
          ),
          Expanded(
            child: tasksAsync.when(
              data: (tasks) {
                if (tasks.isEmpty) {
                  return Center(
                    child: Column(mainAxisSize: MainAxisSize.min, children: [
                      Icon(Icons.task_alt, size: 64, color: Colors.grey[400]),
                      const SizedBox(height: 16),
                      Text('No tasks yet', style: Theme.of(context).textTheme.bodyLarge?.copyWith(color: Colors.grey)),
                    ]),
                  );
                }
                return ReorderableListView.builder(
                  padding: const EdgeInsets.only(bottom: 80),
                  itemCount: tasks.length,
                  onReorder: (oldIndex, newIndex) async {
                    if (newIndex > oldIndex) newIndex--;
                    final reordered = List<Map<String, dynamic>>.from(tasks.map((t) => {'id': t['id'], 'sort_order': tasks.indexOf(t)}));
                    final item = reordered.removeAt(oldIndex);
                    reordered.insert(newIndex, item);
                    for (var i = 0; i < reordered.length; i++) { reordered[i]['sort_order'] = i; }
                    await ref.read(taskNotifierProvider.notifier).reorder(widget.tableId, reordered);
                  },
                  itemBuilder: (context, index) => TaskTile(key: ValueKey(tasks[index]['id']), task: tasks[index], tableId: widget.tableId),
                );
              },
              loading: () => const Center(child: CircularProgressIndicator()),
              error: (e, _) => Center(child: Text('Error: $e')),
            ),
          ),
        ],
      ),
      floatingActionButton: FloatingActionButton.extended(
        onPressed: () => showDialog(context: context, builder: (ctx) => AddTaskDialog(tableId: widget.tableId)),
        icon: const Icon(Icons.add),
        label: const Text('Add Task'),
      ),
    );
  }

  void _showShareDialog(BuildContext context) {
    final usernameCtrl = TextEditingController();
    showDialog(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('Share Table'),
        content: Column(mainAxisSize: MainAxisSize.min, children: [
          TextField(controller: usernameCtrl, decoration: const InputDecoration(labelText: 'Username to share with'), autofocus: true),
        ]),
        actions: [
          TextButton(onPressed: () => Navigator.pop(ctx), child: const Text('Cancel')),
          FilledButton(onPressed: () async {
            final username = usernameCtrl.text.trim();
            if (username.isEmpty) return;
            try {
              await ref.read(tableNotifierProvider.notifier).share(widget.tableId, username, 'write');
              if (ctx.mounted) Navigator.pop(ctx);
            } catch (e) {
              if (ctx.mounted) ScaffoldMessenger.of(ctx).showSnackBar(SnackBar(content: Text('Error: $e')));
            }
          }, child: const Text('Share')),
        ],
      ),
    );
  }
}

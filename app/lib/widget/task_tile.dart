import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../provider/task_provider.dart';

class TaskTile extends ConsumerWidget {
  final Map<String, dynamic> task;
  final String tableId;

  const TaskTile({super.key, required this.task, required this.tableId});

  Color _priorityColor(int priority) {
    switch (priority) {
      case 3: return Colors.red;
      case 2: return Colors.orange;
      case 1: return Colors.blue;
      default: return Colors.grey;
    }
  }

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final isCompleted = task['is_completed'] == true;
    final title = task['title'] as String? ?? '';
    final priority = task['priority'] as int? ?? 0;
    final dueTime = task['due_time'] as int?;
    final version = task['version'] as int? ?? 0;

    return Card(
      margin: const EdgeInsets.symmetric(horizontal: 12, vertical: 4),
      child: ListTile(
        leading: Checkbox(
          value: isCompleted,
          onChanged: (value) {
            ref.read(taskNotifierProvider.notifier).toggleComplete(
              task['id'] as String,
              value ?? false,
              version,
            );
          },
        ),
        title: Text(
          title,
          style: TextStyle(
            decoration: isCompleted ? TextDecoration.lineThrough : null,
            color: isCompleted ? Colors.grey : null,
          ),
        ),
        subtitle: Row(
          children: [
            Container(
              width: 8, height: 8,
              decoration: BoxDecoration(color: _priorityColor(priority), shape: BoxShape.circle),
            ),
            const SizedBox(width: 4),
            if (dueTime != null) Text(
              _formatDueTime(dueTime),
              style: Theme.of(context).textTheme.bodySmall?.copyWith(color: Colors.grey),
            ),
          ],
        ),
        trailing: IconButton(
          icon: const Icon(Icons.delete_outline, size: 20),
          onPressed: () => ref.read(taskNotifierProvider.notifier).delete(task['id'] as String),
        ),
        onTap: () => _showEditDialog(context, ref),
      ),
    );
  }

  String _formatDueTime(int ms) {
    final dt = DateTime.fromMillisecondsSinceEpoch(ms);
    return '${dt.month}/${dt.day} ${dt.hour}:${dt.minute.toString().padLeft(2, '0')}';
  }

  void _showEditDialog(BuildContext context, WidgetRef ref) {
    final titleCtrl = TextEditingController(text: task['title'] as String? ?? '');
    final descCtrl = TextEditingController(text: task['description'] as String? ?? '');

    showDialog(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('Edit Task'),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            TextField(controller: titleCtrl, decoration: const InputDecoration(labelText: 'Title'), autofocus: true),
            const SizedBox(height: 12),
            TextField(controller: descCtrl, decoration: const InputDecoration(labelText: 'Description'), maxLines: 3),
            const SizedBox(height: 12),
            DropdownButtonFormField<int>(
              initialValue: task['priority'] as int? ?? 0,
              decoration: const InputDecoration(labelText: 'Priority'),
              items: const [
                DropdownMenuItem(value: 0, child: Text('None')),
                DropdownMenuItem(value: 1, child: Text('Low')),
                DropdownMenuItem(value: 2, child: Text('Medium')),
                DropdownMenuItem(value: 3, child: Text('High')),
              ],
              onChanged: (_) {},
            ),
          ],
        ),
        actions: [
          TextButton(onPressed: () => Navigator.pop(ctx), child: const Text('Cancel')),
          FilledButton(
            onPressed: () async {
              await ref.read(taskNotifierProvider.notifier).update(task['id'] as String, {
                'title': titleCtrl.text.trim(),
                'description': descCtrl.text.trim(),
                'version': task['version'] ?? 0,
              });
              if (ctx.mounted) Navigator.pop(ctx);
            },
            child: const Text('Save'),
          ),
        ],
      ),
    );
  }
}

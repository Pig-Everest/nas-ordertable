import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:intl/intl.dart';
import '../provider/task_provider.dart';

class AddTaskDialog extends ConsumerStatefulWidget {
  final String tableId;

  const AddTaskDialog({super.key, required this.tableId});

  @override
  ConsumerState<AddTaskDialog> createState() => _AddTaskDialogState();
}

class _AddTaskDialogState extends ConsumerState<AddTaskDialog> {
  final _titleCtrl = TextEditingController();
  final _descCtrl = TextEditingController();
  int _priority = 0;
  DateTime? _dueTime;
  bool _enableReminder = false;
  bool _loading = false;

  @override
  void dispose() {
    _titleCtrl.dispose();
    _descCtrl.dispose();
    super.dispose();
  }

  Future<void> _pickDueDateTime() async {
    final now = DateTime.now();
    final date = await showDatePicker(
      context: context,
      initialDate: _dueTime ?? now,
      firstDate: now.subtract(const Duration(days: 1)),
      lastDate: DateTime(2030),
    );
    if (date == null) return;

    final time = await showTimePicker(
      context: context,
      initialTime: _dueTime != null
          ? TimeOfDay(hour: _dueTime!.hour, minute: _dueTime!.minute)
          : TimeOfDay.now(),
    );
    if (time == null) return;

    setState(() {
      _dueTime = DateTime(date.year, date.month, date.day, time.hour, time.minute);
      _enableReminder = true;
    });
  }

  String get _dueTimeText {
    if (_dueTime == null) return 'Set reminder...';
    return DateFormat('yyyy-MM-dd HH:mm').format(_dueTime!);
  }

  Future<void> _submit() async {
    final title = _titleCtrl.text.trim();
    if (title.isEmpty) return;

    setState(() => _loading = true);

    try {
      await ref.read(taskNotifierProvider.notifier).create(widget.tableId, {
        'title': title,
        'description': _descCtrl.text.trim(),
        'priority': _priority,
        'due_time': _enableReminder && _dueTime != null
            ? _dueTime!.millisecondsSinceEpoch
            : null,
      });
      if (mounted) Navigator.pop(context);
    } catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text('Error: $e')));
      }
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: const Text('Add Task'),
      content: SingleChildScrollView(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            TextField(
              controller: _titleCtrl,
              decoration: const InputDecoration(
                labelText: 'Task Title',
                hintText: 'What needs to be done?',
              ),
              autofocus: true,
              onSubmitted: (_) => _submit(),
            ),
            const SizedBox(height: 12),
            TextField(
              controller: _descCtrl,
              decoration: const InputDecoration(
                labelText: 'Description (optional)',
              ),
              maxLines: 3,
            ),
            const SizedBox(height: 12),
            DropdownButtonFormField<int>(
              value: _priority,
              decoration: const InputDecoration(labelText: 'Priority'),
              items: const [
                DropdownMenuItem(value: 0, child: Text('None')),
                DropdownMenuItem(value: 1, child: Text('Low')),
                DropdownMenuItem(value: 2, child: Text('Medium')),
                DropdownMenuItem(value: 3, child: Text('High')),
              ],
              onChanged: (v) => setState(() => _priority = v ?? 0),
            ),
            const SizedBox(height: 12),
            SwitchListTile(
              contentPadding: EdgeInsets.zero,
              title: const Text('Reminder / Alarm'),
              subtitle: Text(_dueTimeText),
              value: _enableReminder,
              onChanged: (v) {
                setState(() => _enableReminder = v);
                if (v && _dueTime == null) {
                  _pickDueDateTime();
                }
              },
            ),
            if (_enableReminder && _dueTime != null)
              ListTile(
                contentPadding: EdgeInsets.zero,
                leading: const Icon(Icons.alarm),
                title: Text(DateFormat('yyyy-MM-dd HH:mm').format(_dueTime!)),
                trailing: IconButton(
                  icon: const Icon(Icons.edit),
                  onPressed: _pickDueDateTime,
                ),
              ),
          ],
        ),
      ),
      actions: [
        TextButton(onPressed: () => Navigator.pop(context), child: const Text('Cancel')),
        FilledButton(
          onPressed: _loading ? null : _submit,
          child: _loading
              ? const SizedBox(width: 20, height: 20, child: CircularProgressIndicator(strokeWidth: 2))
              : const Text('Add'),
        ),
      ],
    );
  }
}

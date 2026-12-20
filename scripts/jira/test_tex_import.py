"""Kiểm nguồn TEX và điều phối qua Jira giả; không gọi mạng hoặc dùng token thật."""
import copy
import io
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import auth_import
import jira_batch
import tex_import as app
from test_auth_import import FakeJira, META


class TexImportTests(unittest.TestCase):
    def setUp(self):
        self.manifest = app.load_manifest()
        self.engine = jira_batch.BatchImporter(self.manifest, app.render_description)
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.state = Path(self.tmp.name) / 'state.json'
        self.jira = FakeJira()

    def run_mode(self, mode):
        with patch.object(jira_batch, 'preflight', return_value=copy.deepcopy(META)), \
             patch('builtins.input', return_value='YES'), patch('sys.stdout', new=io.StringIO()):
            self.engine.run_online(self.jira, self.manifest, self.state, mode)

    def test_source_has_10_records_9_wbs_and_12_forward_links(self):
        self.assertEqual(len(self.manifest['records']), 10)
        self.assertEqual(len(app.expected_links(self.manifest)), 12)
        tasks = self.manifest['records'][1:]
        self.assertEqual([r['source_id'] for r in tasks], app.ORDER)
        self.assertEqual([r['wbs'] for r in tasks], [[f'TEX-{i:02}'] for i in range(1, 10)])
        self.assertTrue(all('hours_baseline' not in r for r in tasks))
        self.assertEqual(self.manifest['records'][0]['source_id'], 'TEX-EPIC')
        self.assertEqual(len(self.manifest['source_hashes']), 13)
        self.assertIn('docs/design/task-execution-ui.md', self.manifest['source_hashes'])

    def test_adf_keeps_tables_checks_and_reviewed_behavior(self):
        rendered = {}
        for record in self.manifest['records']:
            document = app.render_description(record)
            text = auth_import.adf_text(document)
            self.assertEqual(text.count('Mã nguồn ticket:'), 1)
            self.assertIn(record['source_id'], text)
            self.assertIn('link remote chờ bàn giao', text)
            if record['type'] == 'Task':
                self.assertIn('☐', text)
                tables = [node for node in document['content'] if node['type'] == 'table']
                self.assertEqual(len(tables), 1)
                self.assertTrue(all(len(row['content']) == 2 for row in tables[0]['content']))
                self.assertIn('Đầu ra bàn giao', text)
                self.assertIn('mục 4', text)
            rendered[record['source_id']] = text
        self.assertIn('nghiệm thu', rendered['TEX-EPIC'])
        self.assertIn('RESULT_NOT_FOUND', rendered['TEX-T04'])
        self.assertIn('TASK_SUBMISSION', rendered['TEX-T09'])
        self.assertIn('backend-task-execution-tickets.md#4-cổng-kiểm-theo-phạm-vi',
                      rendered['TEX-T07'])

    def test_plan_and_incomplete_check_do_not_write(self):
        self.run_mode('plan')
        self.assertFalse(self.state.exists())
        with self.assertRaises(app.Stop):
            self.run_mode('check')
        self.assertFalse(self.state.exists())
        self.assertFalse(self.jira.writes)

    def test_apply_rerun_and_check_use_only_tex_fields(self):
        self.run_mode('apply')
        self.assertEqual(len(self.jira.data), 10)
        self.assertEqual(sum(path.endswith('/issueLink') for _, path, _ in self.jira.writes), 12)
        for _, path, body in self.jira.writes:
            if path == '/rest/api/3/issue':
                self.assertLessEqual(set(body['fields']),
                                     {'project', 'issuetype', 'summary', 'description', 'assignee', 'labels', 'parent'})
                self.assertEqual(len(body['fields']['labels']), 3)
                self.assertIn('datn-tex-v1', body['fields']['labels'])
                self.assertIn('task-execution', body['fields']['labels'])
        state = json.loads(self.state.read_text())
        self.assertEqual(state['batch'], 'datn-tex-v1')
        self.assertEqual(self.state.stat().st_mode & 0o777, 0o600)
        before = len(self.jira.writes)
        self.run_mode('apply')
        self.run_mode('check')
        self.assertEqual(len(self.jira.writes), before)

    def test_prior_batches_fields_and_order_are_preserved(self):
        import oap_import
        import pca_import
        import msk_import
        import pst_import
        import mas_import
        for previous in (oap_import, pca_import, msk_import, pst_import, mas_import):
            manifest = previous.load_manifest()
            engine = jira_batch.BatchImporter(manifest, previous.render_description)
            with patch.object(jira_batch, 'preflight', return_value=copy.deepcopy(META)), \
                 patch('builtins.input', return_value='YES'), patch('sys.stdout', new=io.StringIO()):
                engine.run_online(self.jira, manifest, Path(self.tmp.name) / (previous.IMPORT_LABEL + '.json'), 'apply')
        before_data, before_order = copy.deepcopy(self.jira.data), list(self.jira.order)
        self.run_mode('apply')
        self.run_mode('check')
        self.assertEqual({key: self.jira.data[key] for key in before_data}, before_data)
        self.assertEqual([key for key in self.jira.order if key in before_data], before_order)

    def test_lost_create_reconciles_but_hidden_result_stops(self):
        self.jira.lose_create_response = True
        with self.assertRaises(app.Stop):
            self.run_mode('apply')
        self.assertEqual(json.loads(self.state.read_text())['pending']['kind'], 'create')
        before = len(self.jira.writes)
        self.jira.search_hidden = True
        with self.assertRaisesRegex(app.Stop, 'chưa rõ'):
            self.run_mode('apply')
        self.assertEqual(len(self.jira.writes), before)
        self.jira.search_hidden = False
        self.run_mode('apply')
        self.assertEqual(sum(path == '/rest/api/3/issue' for _, path, _ in self.jira.writes), 10)

    def test_parser_rejects_dependency_wbs_heading_and_trace_drift(self):
        source = app.SOURCE.read_text()
        for changed in [
            source.replace('| 1 | TEX-T01 |', '| 2 | TEX-T01 |', 1),
            source.replace('- [ ]', '- Tiêu chí:'),
            source.replace('| TEX-T04 | TEX-04 |', '| TEX-T04 | TEX-03 |', 1),
            source.replace('- Is blocked by: TEX-T01.', '- Is blocked by: TEX-T08.', 1),
            source.replace('### [TEX-T08]', '### [TEX-T99]', 1),
            source.replace('| TEX-01 | — |', '| TEX-01 | TEX-T10 |', 1),
            source.replace('- Blocks: TEX-T02.', '- Blocks: TEX-T03.', 1),
            source.replace('**Summary:** ', '**Summary bị thiếu:** ', 1),
            source.replace('## 1. Epic\n', '## 1. Epic\n\n**Summary:** Duplicate\n', 1),
            source.replace('- WBS: TEX-01.', '- WBS: TEX-01, TEX-01.', 1),
            source.replace('**Truy vết nhập Jira:** `TEX-T01`', '**Truy vết nhập Jira:** `TEX-T99`', 1),
        ]:
            self.assertNotEqual(changed, source)
            fixture = Path(self.tmp.name) / 'tickets.md'
            fixture.write_text(changed)
            with patch.object(app, 'SOURCE', fixture), self.assertRaises(app.Stop):
                app.load_manifest()

    def test_source_link_and_commit_match_all_inputs(self):
        base = 'https://github.com/mingquanjp/prj-manage-system/blob/' + 'a' * 40
        document = app.render_description(self.manifest['records'][1], base)
        links = jira_batch.description_signature(document)[1]
        self.assertTrue(links)
        self.assertTrue(all(href.startswith(base + '/') for _, href in links))
        self.assertTrue(any(href.endswith('#4-cổng-kiểm-theo-phạm-vi') for _, href in links))
        blobs = [file.read_bytes() for file in app.SOURCES]
        with patch.object(app.subprocess, 'check_output', side_effect=blobs) as show:
            app.validate_source_base(base)
        self.assertEqual(show.call_count, len(app.SOURCES))
        with patch.object(app.subprocess, 'check_output', return_value=b'changed'), self.assertRaises(app.Stop):
            app.validate_source_base(base)
        for invalid in ['https://other.invalid/secret',
                        'https://github.com/mingquanjp/prj-manage-system/blob/main']:
            with self.assertRaises(app.Stop):
                app.validate_source_base(invalid)

    def test_foreign_journal_and_symlinks_are_rejected(self):
        for batch in ('datn-auth-v1', 'datn-oap-v1', 'datn-pca-v1', 'datn-msk-v1', 'datn-pst-v1', 'datn-mas-v1'):
            state = {'version': 1, 'batch': batch, 'fingerprint': 'foreign'}
            self.state.write_text(json.dumps(state))
            with patch.object(jira_batch, 'preflight') as preflight, self.assertRaises(app.Stop):
                self.engine.run_online(self.jira, self.manifest, self.state, 'apply')
            preflight.assert_not_called()
            self.assertEqual(json.loads(self.state.read_text()), state)
        with self.assertRaisesRegex(app.Stop, 'journal TEX riêng'):
            app.safe_state_path(app.ROOT / '.local/jira-pca/state.json')
        root = Path(self.tmp.name) / 'root'
        (root / '.local').mkdir(parents=True)
        (root / '.local/jira-tex').symlink_to(self.tmp.name, target_is_directory=True)
        with patch.object(app, 'ROOT', root), self.assertRaisesRegex(app.Stop, 'symlink'):
            app.safe_state_path(root / '.local/jira-tex/state.json')

    def test_offline_does_not_construct_jira_or_touch_credentials_and_journal(self):
        with patch('sys.argv', ['tex_import.py', '--mode', 'plan', '--offline']), \
             patch.object(app, 'Jira') as jira, patch.object(app, 'credentials') as credentials, \
             patch.object(app, 'state_lock') as lock, patch('sys.stdout', new=io.StringIO()):
            app.main()
        jira.assert_not_called()
        credentials.assert_not_called()
        lock.assert_not_called()
        with patch('sys.argv', ['tex_import.py', '--mode', 'diagnose']), \
             patch.object(app, 'credentials', return_value=('example@example.invalid', 'SECRET_MARKER')), \
             patch.object(app, 'board_diagnostics') as diagnose, patch.object(app, 'load_manifest') as manifest, \
             patch.object(app, 'safe_state_path') as state:
            app.main()
        diagnose.assert_called_once()
        manifest.assert_not_called()
        state.assert_not_called()

    def test_fragment_links_resolve_to_ticket_source_in_local_and_remote_adf(self):
        record = self.manifest['records'][1]
        local = auth_import.adf_text(app.render_description(record))
        target = 'docs/proposals/backend-task-execution-tickets.md#4-cổng-kiểm-theo-phạm-vi'
        self.assertIn(target, local)
        base = 'https://github.com/mingquanjp/prj-manage-system/blob/' + 'a' * 40
        links = jira_batch.description_signature(app.render_description(record, base))[1]
        self.assertIn(('mục 4', base + '/' + target), links)

    def test_render_rejects_links_outside_repo_before_online_work(self):
        record = copy.deepcopy(self.manifest['records'][1])
        record['markdown'] += '\n[File](../../../../outside.md)'
        with self.assertRaises(app.Stop):
            app.render_description(record)

    def test_invalid_offline_modes_and_source_drift_stop_before_credentials(self):
        for arguments in [['--mode', 'apply', '--offline'],
                          ['--mode', 'check', '--retry-create', 'TEX-T01']]:
            with self.subTest(arguments=arguments), \
                 patch('sys.argv', ['tex_import.py', *arguments]), \
                 patch.object(app, 'credentials') as credentials, \
                 patch.object(app, 'Jira') as jira, self.assertRaises(app.Stop):
                app.main()
            credentials.assert_not_called()
            jira.assert_not_called()
        base = 'https://github.com/mingquanjp/prj-manage-system/blob/' + 'a' * 40
        with patch('sys.argv', ['tex_import.py', '--offline', '--source-base', base]), \
             patch.object(app.subprocess, 'check_output', return_value=b'drift'), \
             patch.object(app, 'credentials') as credentials, self.assertRaises(app.Stop):
            app.main()
        credentials.assert_not_called()


if __name__ == '__main__':
    unittest.main()

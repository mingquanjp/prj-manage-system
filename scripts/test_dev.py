import importlib.util
from pathlib import Path
import subprocess
import tempfile
import unittest
from unittest.mock import patch

spec = importlib.util.spec_from_file_location('local_dev', Path(__file__).with_name('dev.py'))
dev = importlib.util.module_from_spec(spec)
spec.loader.exec_module(dev)


class DevRunnerTests(unittest.TestCase):
    def test_worktree_uses_shared_owner_state_without_copying_credentials(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / '.git').write_text('gitdir: synthetic')
            common = root / 'main' / '.git'
            result = subprocess.CompletedProcess([], 0, str(common) + '\n', '')
            with patch.object(dev, 'ROOT', root), patch.object(dev.authdb, 'STATE', root / 'unused'), \
                    patch.object(dev.subprocess, 'run', return_value=result) as run:
                dev.configure_runner_state()
                self.assertEqual(dev.authdb.STATE, common.parent / '.local/authdb/state.json')
                self.assertEqual(run.call_args.kwargs['cwd'], root)
                self.assertFalse(dev.authdb.STATE.exists())

    def test_main_checkout_keeps_its_own_state(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / '.git').mkdir()
            original = root / '.local/authdb/state.json'
            with patch.object(dev, 'ROOT', root), patch.object(dev.authdb, 'STATE', original), \
                    patch.object(dev.subprocess, 'run') as run:
                dev.configure_runner_state()
                self.assertEqual(dev.authdb.STATE, original)
                run.assert_not_called()

    def test_worktree_git_failure_does_not_choose_another_database(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / '.git').write_text('gitdir: synthetic')
            original = root / '.local/authdb/state.json'
            result = subprocess.CompletedProcess([], 1, '', 'synthetic failure')
            with patch.object(dev, 'ROOT', root), patch.object(dev.authdb, 'STATE', original), \
                    patch.object(dev.subprocess, 'run', return_value=result):
                with self.assertRaises(dev.authdb.Refused):
                    dev.configure_runner_state()
                self.assertEqual(dev.authdb.STATE, original)

    def test_env_never_inherits_database_or_target(self):
        supplied = {key: 'synthetic' for key in ('DATABASE_URL', 'APP_ENV', 'TEST_DATABASE_URL',
                    'AUTH_TEST_DB_SYSTEM_ID', 'AUTH_LOCAL_DATABASE_URL', 'AUTH_LOCAL_SYSTEM_ID',
                    'TASKASSIGN_API_TARGET', 'PGPASSWORD', 'PATH')}
        self.assertEqual(dev.clean_env(supplied), {'PATH': 'synthetic'})

    def test_busy_port_does_not_kill_or_start_process(self):
        with patch.object(dev.socket, 'socket') as factory, patch.object(dev.subprocess, 'Popen') as start:
            factory.return_value.__enter__.return_value.bind.side_effect = OSError()
            with self.assertRaises(dev.authdb.Refused):
                dev.require_free(5174)
            start.assert_not_called()

    def test_child_failure_stops_before_frontend(self):
        class Exited:
            def poll(self):
                return 1
        class Running:
            stopping = False
        with self.assertRaises(dev.authdb.Refused):
            dev.wait_for_backend(Exited(), Running())

    def test_signals_only_change_supervisor_state(self):
        processes = dev.Processes()
        processes.stop_signal()
        self.assertTrue(processes.stopping)
        self.assertEqual(processes.children, [])


if __name__ == '__main__':
    unittest.main()

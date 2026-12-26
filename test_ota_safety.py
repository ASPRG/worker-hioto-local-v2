import os
import sys
import unittest

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))

from ota_server import is_safe_name


class SafeNameTest(unittest.TestCase):
    def test_plain_names(self):
        for name in ('switch', 'hioto_switch-v2', 'fw-1.0.3.bin'):
            self.assertTrue(is_safe_name(name), name)

    def test_path_escapes(self):
        for name in ('', '.', '..', '../etc', 'a/b', 'a\\b', '/etc', 'C:x'):
            self.assertFalse(is_safe_name(name), name)


if __name__ == '__main__':
    unittest.main()

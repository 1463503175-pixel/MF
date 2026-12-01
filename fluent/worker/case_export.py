"""Read a saved Case in a separate Fluent 2024 R2 process. No solver steps.
Keep the native export and round-trip evidence; never synthesize .set from H5.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys


def tui_path(path):
    path = str(Path(path).absolute()).replace('\\', '/')
    if any(c in path for c in ('"', '\r', '\n', '\x00')):
        raise ValueError('Fluent 路径含不支持的字符')
    return '"' + path + '"'


def journal(case):
    return ('/file/read-case ' + tui_path(case) + '\n'
            '/file/write-settings case.set\n'
            '/file/read-settings case.set\n'
            '/file/write-settings readback.set\n'
            '/exit yes\n')


def select_case(path, explicit=None):
    p = Path(path).resolve()
    if not p.is_file():
        raise FileNotFoundError(p)
    if p.name.lower().endswith('.cas.h5'):
        return p
    if not p.name.lower().endswith('.dat.h5'):
        raise ValueError('请选择 .cas.h5 或 .dat.h5')
    from af_pairing import resolve_saved_pair
    return resolve_saved_pair(p, explicit_case=explicit or None)[0]


def export_case(case, fluent, output):
    case, fluent, output = (Path(p).resolve() for p in (case, fluent, output))
    if not case.is_file() or not case.name.lower().endswith('.cas.h5'):
        raise ValueError('必须是现有 Fluent Case 文件')
    if not fluent.is_file():
        raise FileNotFoundError('Fluent 启动程序不存在: ' + str(fluent))
    output.mkdir(parents=True, exist_ok=True)
    paths = [output / name for name in ('export.jou', 'case.set', 'readback.set', 'fluent.log')]
    if any(p.exists() for p in paths):
        raise FileExistsError('导出任务目录已有文件，禁止覆盖')
    encoding = 'mbcs' if os.name == 'nt' else 'utf-8'
    # Strict local codepage: do not silently replace nonrepresentable characters.
    with paths[0].open('xb') as f:
        f.write(journal(case).encode(encoding, errors='strict'))
    args = [str(fluent), '3ddp', '-g', '-t1', '-wait', '-i', 'export.jou']
    with paths[3].open('xb') as log:
        result = subprocess.run(args, cwd=output, stdin=subprocess.DEVNULL,
                                stdout=log, stderr=subprocess.STDOUT,
                                creationflags=getattr(subprocess, 'CREATE_NO_WINDOW', 0))
    a, b = paths[1:3]
    meta = {'file': str(a), 'readback_file': str(b), 'fluent_log': str(paths[3]),
            'case': str(case), 'fluent_exit_code': result.returncode,
            'scope': 'native user-modified settings; not complete physical condition certification'}
    if result.returncode != 0 or not a.is_file() or a.stat().st_size < 32:
        return dict(meta, status='case_settings_error', detail='Fluent 未成功生成原生设置文件，请查看 fluent.log；不自动重试。')
    meta['sha256'] = hashlib.sha256(a.read_bytes()).hexdigest()
    if not b.is_file() or b.stat().st_size < 32:
        return dict(meta, status='case_settings_unverified', detail='已保留原生导出文件，但缺少回读文件，不设为已核验基准。')
    from af_set_compare import compare_settings_files, zone_signature
    try:
        zone_signature(a)
        check = compare_settings_files(a, b)
    except Exception as exc:
        check = {'match': False, 'detail': str(exc)}
    meta['comparison'] = check
    if not check.get('match'):
        return dict(meta, status='case_settings_unverified', detail='已导出 .set，但回读未证实一致；保留文件及日志，不自动设为基准。')
    return dict(meta, status='settings_exported', detail='已从独立 Fluent 会话导出 .set，用户修改项回读一致。')


def main():
    p = argparse.ArgumentParser()
    p.add_argument('--file', required=True)
    p.add_argument('--case-file')
    p.add_argument('--fluent', required=True)
    p.add_argument('--output-dir', required=True)
    p.add_argument('--copy-directory')
    a = p.parse_args()
    try:
        res = export_case(select_case(a.file, a.case_file), a.fluent, a.output_dir)
        if a.copy_directory and res.get('status') == 'settings_exported':
            source = Path(res['file'])
            stem = Path(a.file).name[:-7]
            destination = Path(a.copy_directory) / (stem + '-' + source.parent.name + '.set')
            try:
                data = source.read_bytes()
                with destination.open('xb') as exported:
                    exported.write(data)
                res['case_directory_copy'] = str(destination)
                res['detail'] += ' H5 同目录副本：' + str(destination)
            except OSError as exc:
                res['detail'] += ' H5 同目录副本未保存，任务目录保留原文件：' + str(exc)
    except Exception as exc:
        res = {'status': 'case_settings_error', 'detail': str(exc)}
    print(json.dumps(res, ensure_ascii=False))

if __name__ == '__main__':
    main()

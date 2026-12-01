"""Run an AF worker and expose only its artifact paths to the MF interface."""
import contextlib
import io
import json
from pathlib import Path
import runpy
import sys


def main():
    worker, *args = sys.argv[1:]
    if worker not in {"af_h5_offline.py", "af_compare.py", "case_export.py"}:
        raise ValueError(worker)
    file = Path(__file__).with_name(worker)
    sys.argv = [str(file), *args]
    output = io.StringIO()
    try:
        with contextlib.redirect_stdout(output):
            runpy.run_path(str(file), run_name="__main__")
        raw = output.getvalue().strip()
        try:
            result = json.loads(raw)
        except ValueError:
            result = json.loads(raw.rsplit("\n", 1)[-1])
        print(json.dumps({key: result.get(key) for key in (
            "html_file", "case_directory_copy", "detail", "status",
            "physical_analysis_status",
        )}, ensure_ascii=False, allow_nan=False))
    except (Exception, SystemExit):
        print(output.getvalue(), file=sys.stderr, end="")
        raise


if __name__ == "__main__":
    main()

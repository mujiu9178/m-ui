"""Exercise the SSH-style installation prompts without installing software."""
import os
import pty
import select
import subprocess
import time


def run_wizard(answers):
    pid, fd = pty.fork()
    if pid == 0:
        os.execv("/bin/bash", ["bash", "-c", 'source ./install.sh; prompt_config; printf "RESULT:%s:%s\\n" "$PANEL_USER" "$PANEL_PORT"'])
    output = b""
    try:
        for prompt, answer in answers:
            deadline = time.monotonic() + 10
            while prompt.encode() not in output:
                if time.monotonic() > deadline:
                    raise AssertionError("prompt timed out: " + output.decode(errors="replace"))
                readable, _, _ = select.select([fd], [], [], 1)
                if readable:
                    output += os.read(fd, 4096)
            output = b""
            os.write(fd, (answer + "\n").encode())
        deadline = time.monotonic() + 10
        while b"RESULT:" not in output and time.monotonic() < deadline:
            readable, _, _ = select.select([fd], [], [], 1)
            if readable:
                try:
                    output += os.read(fd, 4096)
                except OSError:
                    break
        _, status = os.waitpid(pid, 0)
        if status != 0:
            raise AssertionError("wizard exited unsuccessfully: " + output.decode(errors="replace"))
        return output.decode(errors="replace")
    finally:
        os.close(fd)


assert "RESULT:admin:54321" in run_wizard([("用户名", ""), ("面板端口", "")])
assert "RESULT:custom-user:8443" in run_wizard([("用户名", "custom-user"), ("面板端口", "8443")])
assert "RESULT:alice:443" in run_wizard([("用户名", "alice"), ("面板端口", "99999"), ("面板端口", "443")])
result = subprocess.run(["bash", "-c", "source ./install.sh; prompt_config"], stdin=subprocess.DEVNULL, capture_output=True, text=True, env={"PATH": os.environ["PATH"]})
assert result.returncode != 0 and "没有交互终端" in result.stderr
print("installer wizard tests passed")

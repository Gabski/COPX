"""COPX Process Manager."""

import os
import signal
import sys
import time
from pathlib import Path
from typing import Optional

def write_pid(program_dir: str) -> None:
    """Write current process ID to .copx.pid file."""
    pid_file = Path(program_dir) / '.copx.pid'
    pid_file.write_text(str(os.getpid()))

def read_pid(program_dir: str) -> Optional[int]:
    """Read process ID from .copx.pid file."""
    pid_file = Path(program_dir) / '.copx.pid'
    if pid_file.exists():
        try:
            return int(pid_file.read_text())
        except:
            return None
    return None

def cleanup_pid(program_dir: str) -> None:
    """Remove .copx.pid file."""
    pid_file = Path(program_dir) / '.copx.pid'
    if pid_file.exists():
        pid_file.unlink()

def is_running(program_dir: str) -> bool:
    """Check if a COPX program is running in the directory."""
    pid = read_pid(program_dir)
    if pid is None:
        return False
    
    try:
        # Check if process exists
        os.kill(pid, 0)
        return True
    except OSError:
        cleanup_pid(program_dir)
        return False

def stop_program(program_dir: str, timeout: int = 5) -> bool:
    """Stop a running COPX program.
    
    Args:
        program_dir: Directory containing the COPX program
        timeout: Maximum seconds to wait for graceful shutdown
    
    Returns:
        bool: True if program was stopped, False if no program was running
    """
    pid = read_pid(program_dir)
    if pid is None:
        return False
    
    try:
        # Try graceful shutdown first
        os.kill(pid, signal.SIGINT)
        
        # Wait for process to end
        start_time = time.time()
        while time.time() - start_time < timeout:
            try:
                os.kill(pid, 0)
                time.sleep(0.1)
            except OSError:
                cleanup_pid(program_dir)
                return True
        
        # Force kill if still running
        os.kill(pid, signal.SIGKILL)
        cleanup_pid(program_dir)
        return True
        
    except OSError:
        cleanup_pid(program_dir)
        return False

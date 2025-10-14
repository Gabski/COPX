"""System information source for COPX."""

import logging
import psutil
from typing import Any, Dict

logger = logging.getLogger(__name__)

def initialize():
    """Initialize system monitoring."""
    psutil.cpu_percent(interval=None)  # First call to initialize

def get_stats() -> Dict[str, Any]:
    """Get current system statistics."""
    memory = psutil.virtual_memory()
    cpu_percent = psutil.cpu_percent(interval=None)  # Non-blocking after first call
    
    return {
        "memory_percent": round(memory.percent, 1),
        "memory_used": f"{memory.used / (1024*1024*1024):.1f}GB",
        "memory_total": f"{memory.total / (1024*1024*1024):.1f}GB",
        "cpu_percent": round(cpu_percent, 1)
    }

def check_network() -> str:
    """Check network connectivity."""
    import requests
    try:
        requests.get("https://8.8.8.8", timeout=1)
        return "online"
    except:
        return "offline"

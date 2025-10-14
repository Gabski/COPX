"""UI actions for COPX."""

import logging
import sys

logger = logging.getLogger(__name__)

def _format_message(prefix: str, message: str) -> str:
    """Format message with color and prefix."""
    colors = {
        'ALERT': '\033[91m',  # Red
        'INFO': '\033[94m',   # Blue
        'UI': '\033[92m',     # Green
        'END': '\033[0m'      # Reset
    }
    
    return f"{colors[prefix]}[{prefix}] {message}{colors['END']}"

def set_theme(theme: str):
    """Set the UI theme."""
    message = _format_message('UI', f"Theme set to {theme}")
    print(message, file=sys.stderr)
    logger.info(f"Theme set to {theme}")

def show_alert(message: str):
    """Show an alert message."""
    formatted = _format_message('ALERT', message)
    print(formatted, file=sys.stderr)
    logger.warning(message)

def log_info(message: str):
    """Log an informational message."""
    formatted = _format_message('INFO', message)
    print(formatted, file=sys.stderr)
    logger.info(message)

def dim_display(level: float):
    """Dim the display to a specific level."""
    message = _format_message('UI', f"Dimming display to {level*100:.0f}%")
    print(message, file=sys.stderr)
    logger.info(f"Dimming display to {level*100:.0f}%")

def restore_display():
    """Restore display to normal brightness."""
    message = _format_message('UI', "Display restored")
    print(message, file=sys.stderr)
    logger.info("Display restored")
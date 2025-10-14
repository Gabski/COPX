"""COPX Engine - Core runtime for context evaluation and rule execution."""

import datetime
import importlib.util
import logging
import signal
import sys
import time
from pathlib import Path
from typing import Any, Dict, List, Optional

from .context_manager import ContextManager

logger = logging.getLogger(__name__)

class Rule:
    """Represents a COPX rule with conditions and actions."""
    
    def __init__(self, name: str, priority: int, condition: str, action: str):
        self.name = name
        self.priority = priority
        self.condition = condition
        self.action = action
        self._action_module = None
        self._action_func = None

    def evaluate(self, ctx: Dict[str, Any]) -> bool:
        """Evaluate rule condition against current context."""
        try:
            now = datetime.datetime.now()
            hour = now.hour
            
            # Parse condition for demo
            condition = self.condition.strip()
            
            if "time.local.hour in" in condition:
                range_str = condition.split("[")[1].split("]")[0]
                start, end = map(int, range_str.split(".."))
                if hour >= start or hour < end:  # Handle wrap-around at midnight
                    return True
                return False
            
            elif "ctx.system.memory_percent >" in condition:
                threshold = float(condition.split(">")[1].strip())
                return ctx.get("system", {}).get("memory_percent", 0) > threshold
            
            elif "ctx.system.cpu_percent >" in condition:
                threshold = float(condition.split(">")[1].strip())
                return ctx.get("system", {}).get("cpu_percent", 0) > threshold
            
            elif "ctx.gold.price !=" in condition:
                return "gold" in ctx and ctx["gold"].get("price") is not None
            
            return False  # Default to false for safety
            
        except Exception as e:
            logger.error(f"Error evaluating rule {self.name}: {e}")
            return False

    def _load_action(self, action_path: str) -> None:
        """Load action module and function."""
        if self._action_module is not None:
            return
            
        try:
            # Parse action module and function
            module_name, func_name = action_path.split(".")
            
            # Load module
            spec = importlib.util.spec_from_file_location(
                module_name,
                str(Path("actions") / f"{module_name}.py")
            )
            if spec is None or spec.loader is None:
                raise ImportError(f"Could not load action module: {module_name}")
            
            module = importlib.util.module_from_spec(spec)
            spec.loader.exec_module(module)
            
            # Get function
            self._action_module = module
            self._action_func = getattr(module, func_name)
            
        except Exception as e:
            logger.error(f"Error loading action {action_path}: {e}")
            raise

    def execute(self, ctx: Dict[str, Any]) -> None:
        """Execute rule action."""
        try:
            action = self.action.strip()
            
            # Parse action call
            if "(" in action and ")" in action:
                action_path = action.split("(")[0]
                args_str = action.split("(")[1].split(")")[0]
                
                # Load action module and function
                self._load_action(action_path)
                
                # Parse arguments
                args = []
                kwargs = {}
                
                if args_str:
                    # Replace context variables
                    for key in ctx:
                        if isinstance(ctx[key], dict):
                            for subkey, value in ctx[key].items():
                                placeholder = f"${{ctx.{key}.{subkey}}}"
                                if placeholder in args_str:
                                    args_str = args_str.replace(placeholder, str(value))
                    
                    # Clean up string arguments
                    args_str = args_str.replace('"', '').replace("'", "")
                    args = [arg.strip() for arg in args_str.split(",")]
                
                # Execute action
                if self._action_func:
                    self._action_func(*args, **kwargs)
                    logger.info(f"Rule {self.name} executed successfully")
            
        except Exception as e:
            logger.error(f"Error executing rule {self.name}: {e}")

class Engine:
    """COPX runtime engine."""
    
    def __init__(self, config_path: str):
        self.context_manager = ContextManager(config_path)
        self.rules: List[Rule] = []

    def add_rule(self, rule: Rule) -> None:
        """Register a new rule."""
        self.rules.append(rule)
        # Sort rules by priority (highest first)
        self.rules.sort(key=lambda r: -r.priority)
        logger.info(f"Added rule: {rule.name} (priority: {rule.priority})")

    def evaluate_rules(self) -> None:
        """Evaluate all rules against current context."""
        # Get current context state
        ctx = self.context_manager.state
        
        # Log active rules
        active_rules = []
        for rule in self.rules:
            try:
                if rule.evaluate(ctx):
                    active_rules.append(rule.name)
                    rule.execute(ctx)
            except Exception as e:
                logger.error(f"Error evaluating rule {rule.name}: {e}")
        
        if active_rules:
            logger.info(f"Active rules: {', '.join(active_rules)}")
        else:
            logger.debug("No active rules")

    def run(self) -> None:
        """Run the engine continuously."""
        def handle_exit(signum, frame):
            logger.info("Shutting down COPX engine...")
            sys.exit(0)

        # Register signal handlers
        signal.signal(signal.SIGINT, handle_exit)
        signal.signal(signal.SIGTERM, handle_exit)

        logger.info("Starting COPX engine... (Press Ctrl+C to quit)")
        while True:
            try:
                # Update context
                self.context_manager.update()
                
                # Evaluate rules
                self.evaluate_rules()
                
                # Simple fixed interval
                time.sleep(1)
            except KeyboardInterrupt:
                handle_exit(None, None)
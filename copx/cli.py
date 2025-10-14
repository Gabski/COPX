"""COPX CLI - Command-line interface for running COPX programs."""

import logging
import os
import sys
from pathlib import Path
from typing import Optional

import click

from .loader import ProgramLoader
from .process import is_running, stop_program, write_pid, cleanup_pid

def setup_logging(verbose: bool) -> None:
    """Configure logging."""
    level = logging.DEBUG if verbose else logging.INFO
    logging.basicConfig(
        level=level,
        format='%(asctime)s - %(name)s - %(levelname)s - %(message)s'
    )

def ensure_not_running(program_dir: str) -> None:
    """Ensure no COPX program is running in the directory."""
    if is_running(program_dir):
        click.echo("Error: A COPX program is already running in this directory.")
        click.echo("Use 'copx stop' to stop it first.")
        sys.exit(1)

@click.group()
def cli():
    """COPX - Context-Oriented Programming eXtended"""
    pass

@cli.command()
@click.argument('project_dir', type=click.Path(exists=True))
@click.option('-v', '--verbose', is_flag=True, help='Enable verbose logging')
@click.option('-t', '--time', 'runtime', type=int, help='Run time in seconds (run indefinitely if not specified)')
def run(project_dir: str, verbose: bool, runtime: Optional[int] = None) -> None:
    """Run a COPX program."""
    setup_logging(verbose)
    ensure_not_running(project_dir)
    
    try:
        # Load program
        loader = ProgramLoader(project_dir)
        
        # Create and run engine
        engine = loader.create_engine()
        
        # Write PID file
        write_pid(project_dir)
        
        try:
            if runtime is not None:
                click.echo(f"Running COPX program for {runtime} seconds...")
                engine.run(runtime)
            else:
                click.echo("Running COPX program indefinitely (Ctrl+C to stop)...")
                engine.run()
        except KeyboardInterrupt:
            click.echo("\nStopping COPX program...")
        finally:
            cleanup_pid(project_dir)
            
    except Exception as e:
        click.echo(f"Error: {e}")
        sys.exit(1)

@cli.command()
@click.argument('project_dir', type=click.Path(exists=True))
def validate(project_dir: str) -> None:
    """Validate a COPX program without running it."""
    try:
        loader = ProgramLoader(project_dir)
        engine = loader.create_engine()
        
        click.echo("✓ Configuration loaded successfully")
        click.echo(f"✓ Found {len(loader.rules)} rules")
        click.echo("✓ All files loaded successfully")
        
    except Exception as e:
        click.echo(f"Error: {e}")
        sys.exit(1)

@cli.command()
@click.argument('project_dir', type=click.Path(exists=True))
def stop(project_dir: str) -> None:
    """Stop a running COPX program."""
    if stop_program(project_dir):
        click.echo("COPX program stopped successfully")
    else:
        click.echo("No running COPX program found")

@cli.command()
@click.argument('project_dir', type=click.Path(exists=True))
def status(project_dir: str) -> None:
    """Check if a COPX program is running."""
    if is_running(project_dir):
        click.echo("COPX program is running")
    else:
        click.echo("No COPX program is running")
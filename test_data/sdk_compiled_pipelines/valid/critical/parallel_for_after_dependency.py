from kfp import compiler
from kfp import dsl
from kfp import kubernetes
from kfp.dsl import PipelineTask


def add_pip_index_configuration(task: PipelineTask):
    kubernetes.use_config_map_as_env(
        task,
        config_map_name='ds-pipeline-custom-env-vars',
        config_map_key_to_env={
            'pip_index_url': 'PIP_INDEX_URL',
            'pip_trusted_host': 'PIP_TRUSTED_HOST'
        },
    )


@dsl.component
def print_op(message: str) -> str:
    print(message)
    return message


@dsl.pipeline()
def loop_with_after_dependency_set():
    with dsl.ParallelFor([1, 2, 3]):
        one = print_op(message='foo')
        add_pip_index_configuration(one)
    # Ensure that the dependecy is set downstream for all loop iterations
    two = print_op(message='bar').after(one)
    add_pip_index_configuration(two)
    three = print_op(message='baz').after(one)
    add_pip_index_configuration(three)


if __name__ == '__main__':
    compiler.Compiler().compile(
        pipeline_func=loop_with_after_dependency_set,
        package_path=__file__.replace('.py', '.yaml'))

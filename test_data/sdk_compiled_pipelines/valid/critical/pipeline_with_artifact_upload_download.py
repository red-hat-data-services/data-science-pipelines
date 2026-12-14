# Copyright 2022 The Kubeflow Authors
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#      http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
"""Pipeline using ExitHandler with PipelineTaskFinalStatus."""

from kfp import compiler
from kfp import dsl
from kfp import kubernetes
from kfp.dsl import Dataset
from kfp.dsl import Input
from kfp.dsl import Output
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
def download_dataset_and_upload_as_artifact(output_dataset: Output[Dataset]):
    """Write a small CSV dataset and upload it as an artifact."""
    data = ('sepal_length,sepal_width,petal_length,petal_width,label\n'
            '5.1,3.5,1.4,0.2,Iris-setosa\n'
            '4.9,3.0,1.4,0.2,Iris-setosa\n'
            '7.0,3.2,4.7,1.4,Iris-versicolor\n'
            '6.3,3.3,6.0,2.5,Iris-virginica\n')
    with open(output_dataset.path, 'w') as f:
        f.write(data)
    print(f"Saved dataset to {output_dataset.path}")


@dsl.component
def print_dataset_info(dataset: Input[Dataset]):
    print('Information about the artifact')
    print('Name:', dataset.name)
    print('URI:', dataset.uri)
    with open(dataset.path) as f:
        content = f.read()
    assert 'Iris-setosa' in content, 'The downloaded artifact content does not match the expected dataset'
    assert 'download-dataset-and-upload-as-artifact' in dataset.uri, "The URI of the downloaded artifact does not match the expected function's name that generated it"


@dsl.pipeline(
    name='pipeline-with-datasets',
    description='Write a dataset, upload it as an artifact and print its metadata'
)
def my_pipeline():
    downloaded_dataset = download_dataset_and_upload_as_artifact()
    add_pip_index_configuration(downloaded_dataset)
    print_dataset_info_task = print_dataset_info(
        dataset=downloaded_dataset.output)
    add_pip_index_configuration(print_dataset_info_task)


if __name__ == '__main__':
    compiler.Compiler().compile(
        pipeline_func=my_pipeline,
        package_path=__file__.replace('.py', '.yaml'))

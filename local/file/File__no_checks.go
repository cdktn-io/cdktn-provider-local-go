// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

//go:build no_runtime_type_checking

package file

// Building without runtime type checking enabled, so all the below just return nil

func (f *jsiiProxy_File) validateAddDependsOnParameters(dependency cdktn.ITerraformDependable) error {
	return nil
}

func (f *jsiiProxy_File) validateAddMoveTargetParameters(moveTarget *string) error {
	return nil
}

func (f *jsiiProxy_File) validateAddOverrideParameters(path *string, value interface{}) error {
	return nil
}

func (f *jsiiProxy_File) validateGetAnyMapAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (f *jsiiProxy_File) validateGetBooleanAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (f *jsiiProxy_File) validateGetBooleanMapAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (f *jsiiProxy_File) validateGetListAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (f *jsiiProxy_File) validateGetNumberAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (f *jsiiProxy_File) validateGetNumberListAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (f *jsiiProxy_File) validateGetNumberMapAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (f *jsiiProxy_File) validateGetStringAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (f *jsiiProxy_File) validateGetStringMapAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (f *jsiiProxy_File) validateImportFromParameters(id *string) error {
	return nil
}

func (f *jsiiProxy_File) validateInstanceFqnParameters(key interface{}) error {
	return nil
}

func (f *jsiiProxy_File) validateInterpolationForAttributeParameters(terraformAttribute *string) error {
	return nil
}

func (f *jsiiProxy_File) validateMarkWriteOnlyAttributeParameters(value interface{}) error {
	return nil
}

func (f *jsiiProxy_File) validateMoveFromIdParameters(id *string) error {
	return nil
}

func (f *jsiiProxy_File) validateMoveToParameters(moveTarget *string, index interface{}) error {
	return nil
}

func (f *jsiiProxy_File) validateMoveToIdParameters(id *string) error {
	return nil
}

func (f *jsiiProxy_File) validateOverrideLogicalIdParameters(newLogicalId *string) error {
	return nil
}

func (f *jsiiProxy_File) validateRegisterProviderFeatureUsageParameters(feature cdktn.ProviderFeature) error {
	return nil
}

func validateFile_GenerateConfigForImportParameters(scope constructs.Construct, importToId *string, importFromId *string) error {
	return nil
}

func validateFile_IsConstructParameters(x interface{}) error {
	return nil
}

func validateFile_IsTerraformElementParameters(x interface{}) error {
	return nil
}

func validateFile_IsTerraformResourceParameters(x interface{}) error {
	return nil
}

func (j *jsiiProxy_File) validateSetConnectionParameters(val interface{}) error {
	return nil
}

func (j *jsiiProxy_File) validateSetContentParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_File) validateSetContentBase64Parameters(val *string) error {
	return nil
}

func (j *jsiiProxy_File) validateSetCountParameters(val interface{}) error {
	return nil
}

func (j *jsiiProxy_File) validateSetDirectoryPermissionParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_File) validateSetFilenameParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_File) validateSetFilePermissionParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_File) validateSetLifecycleParameters(val *cdktn.TerraformResourceLifecycle) error {
	return nil
}

func (j *jsiiProxy_File) validateSetProvisionersParameters(val *[]interface{}) error {
	return nil
}

func (j *jsiiProxy_File) validateSetSensitiveContentParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_File) validateSetSourceParameters(val *string) error {
	return nil
}

func validateNewFileParameters(scope constructs.Construct, id *string, config *FileConfig) error {
	return nil
}


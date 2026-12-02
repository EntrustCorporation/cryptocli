/*
 Copyright 2026 Entrust Corporation

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

https://www.apache.org/licenses/LICENSE-2.0

 Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// logoutCmd represents the logout command
var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Logout and invalidate the current session",
	Run: func(cmd *cobra.Command, args []string) {
		params := map[string]interface{}{}

		jsonParams, err := json.Marshal(params)
		if err != nil {
			fmt.Println("Error building JSON request: ", err)
			os.Exit(1)
		}

		vaultId := GetVaultId()
		if vaultId == "" {
			fmt.Printf("\nLogout failed:\nVault ID not found in token file. Please login again to update your session.\n")
			os.Exit(1)
		}

		endpoint := GetEndPoint("", "1.0", "Logout/"+vaultId)
		_, err = DoPost2(endpoint, GetCACertFile(),
			AuthTokenKV(),
			jsonParams, ContentTypeJSON, nil, nil)
		if err != nil {
			fmt.Printf("\nLogout failed:\n%v\n", err)
			os.Exit(1)
		}

		fmt.Printf("\nLogout is successful.\n\n")
	},
}

func init() {
	rootCmd.AddCommand(logoutCmd)
}
